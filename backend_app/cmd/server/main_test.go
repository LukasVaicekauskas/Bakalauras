package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"familytree/backend/internal/api"
	"familytree/backend/internal/db"
	dbschema "familytree/backend/sql"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListenAddr_default(t *testing.T) {
	t.Setenv("ADDR", "")
	if got := listenAddr(); got != ":8080" {
		t.Fatalf("got %q", got)
	}
}

func TestListenAddr_fromEnv(t *testing.T) {
	t.Setenv("ADDR", " 127.0.0.1:9090 ")
	if got := listenAddr(); got != "127.0.0.1:9090" {
		t.Fatalf("got %q", got)
	}
}

func TestDatabaseDSN_default(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	got := databaseDSN()
	if !strings.Contains(got, "familytree") {
		t.Fatalf("got %q", got)
	}
}

func TestDatabaseDSN_fromEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", " postgres://custom/db ")
	if got := databaseDSN(); got != "postgres://custom/db" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveMediaDir_default(t *testing.T) {
	t.Setenv("MEDIA_PATH", "")
	if got := resolveMediaDir(); got != "./data/media" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveMediaDir_fromEnv(t *testing.T) {
	t.Setenv("MEDIA_PATH", " /var/media ")
	if got := resolveMediaDir(); got != "/var/media" {
		t.Fatalf("got %q", got)
	}
}

func TestPrepareDirs_createsAndReturnsAbsolutePath(t *testing.T) {
	root := t.TempDir()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	abs, err := prepareDirs("./data/media")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(abs) {
		t.Fatalf("expected absolute path, got %q", abs)
	}
	for _, p := range []string{"data", filepath.Join("data", "media")} {
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			t.Fatalf("missing dir %q: %v", p, err)
		}
	}
	want, err := filepath.EvalSymlinks(filepath.Join(root, "data", "media"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := filepath.EvalSymlinks(abs)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestConnectDatabase_openFails(t *testing.T) {
	orig := dbOpen
	dbOpen = func(driver, dsn string) (*sql.DB, error) {
		return nil, errors.New("open failed")
	}
	defer func() { dbOpen = orig }()

	_, err := connectDatabase(context.Background(), "dsn")
	if err == nil || !strings.Contains(err.Error(), "open failed") {
		t.Fatalf("err = %v", err)
	}
}

func TestConnectDatabase_pingFails(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	mock.ExpectPing().WillReturnError(errors.New("ping failed"))

	orig := dbOpen
	dbOpen = func(driver, dsn string) (*sql.DB, error) {
		if driver != "pgx" || dsn != "test-dsn" {
			t.Fatalf("driver=%q dsn=%q", driver, dsn)
		}
		return raw, nil
	}
	defer func() { dbOpen = orig }()

	_, err = connectDatabase(context.Background(), "test-dsn")
	if err == nil || !strings.Contains(err.Error(), "ping failed") {
		t.Fatalf("err = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConnectDatabase_schemaFails(t *testing.T) {
	raw, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	mock.ExpectPing()
	mock.ExpectExec(dbschema.Schema).WillReturnError(errors.New("schema failed"))

	orig := dbOpen
	dbOpen = func(string, string) (*sql.DB, error) { return raw, nil }
	defer func() { dbOpen = orig }()

	_, err = connectDatabase(context.Background(), "test-dsn")
	if err == nil || !strings.Contains(err.Error(), "schema failed") {
		t.Fatalf("err = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConnectDatabase_success(t *testing.T) {
	raw, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectPing()
	mock.ExpectExec(dbschema.Schema).WillReturnResult(sqlmock.NewResult(0, 0))

	orig := dbOpen
	dbOpen = func(string, string) (*sql.DB, error) { return raw, nil }
	defer func() { dbOpen = orig }()

	got, err := connectDatabase(context.Background(), "test-dsn")
	if err != nil {
		t.Fatal(err)
	}
	if got != raw {
		t.Fatal("expected same *sql.DB")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	_ = got.Close()
}

func TestBuildAppHandler_health(t *testing.T) {
	raw, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()

	srv := api.NewServer(db.New(raw), raw, nil)
	h := buildAppHandler(srv)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("body %q", rec.Body.String())
	}
}

func TestBuildAppHandler_corsPreflight(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")

	raw, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()

	srv := api.NewServer(db.New(raw), raw, nil)
	h := buildAppHandler(srv)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	allowOrigin := rec.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://localhost:5173" {
		t.Fatalf("Access-Control-Allow-Origin = %q", allowOrigin)
	}
}
