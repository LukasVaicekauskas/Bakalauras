package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"familytree/backend/internal/api"
	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	dbschema "familytree/backend/sql"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func corsAllowedOrigins() []string {
	if v := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	}
}

func listenAddr() string {
	if addr := strings.TrimSpace(os.Getenv("ADDR")); addr != "" {
		return addr
	}
	return ":8080"
}

func databaseDSN() string {
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); dsn != "" {
		return dsn
	}
	return "postgres://postgres:postgres@127.0.0.1:5432/familytree?sslmode=disable"
}

func resolveMediaDir() string {
	if mediaDir := strings.TrimSpace(os.Getenv("MEDIA_PATH")); mediaDir != "" {
		return mediaDir
	}
	return "./data/media"
}

func prepareDirs(mediaDir string) (string, error) {
	if err := os.MkdirAll("data", 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Abs(mediaDir)
}

var dbOpen = sql.Open

func connectDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	raw, err := dbOpen("pgx", dsn)
	if err != nil {
		return nil, err
	}

	raw.SetMaxOpenConns(25)
	raw.SetMaxIdleConns(5)
	raw.SetConnMaxLifetime(30 * time.Minute)

	if err := raw.PingContext(ctx); err != nil {
		_ = raw.Close()
		return nil, err
	}

	if _, err := raw.Exec(dbschema.Schema); err != nil {
		_ = raw.Close()
		return nil, err
	}

	return raw, nil
}

func buildAppHandler(srv *api.Server) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(api.LimitRequestBody)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   corsAllowedOrigins(),
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
	r.Mount("/", srv.Routes())
	return r
}

func main() {
	addr := listenAddr()
	dsn := databaseDSN()

	mediaDir := resolveMediaDir()
	mediaAbs, err := prepareDirs(mediaDir)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	raw, err := connectDatabase(ctx, dsn)
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer raw.Close()

	repositories := db.New(raw)
	mediaStore := &media.Store{Root: mediaAbs}
	srv := api.NewServer(repositories, raw, mediaStore)

	log.Printf("listening on %s (postgres media=%s)", addr, mediaAbs)
	if err := http.ListenAndServe(addr, buildAppHandler(srv)); err != nil {
		log.Fatal(err)
	}
}
