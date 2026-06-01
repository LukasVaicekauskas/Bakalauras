package api

import (
	"database/sql"
	"net/http"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

// Server wires HTTP handlers to domain services.
type Server struct {
	Auth        *AuthHandler
	Trees       *TreeHandler
	People      *PeopleHandler
	Events      *EventHandler
	Attachments *AttachmentHandler
	Gedcom      *GedcomHandler
	Media       *media.Store
}

// NewServer constructs handlers and their backing services.
func NewServer(repositories *db.Repositories, raw *sql.DB, mediaStore *media.Store) *Server {
	personSvc := &service.PersonService{
		Repo:        repositories.People,
		Attachments: repositories.Attachments,
		DB:          raw,
	}

	relSvc := &service.RelationshipService{
		Relationships: repositories.Relationships,
		People:        repositories.People,
	}
	authSvc := &service.AuthService{
		Users:    repositories.Users,
		Sessions: repositories.Sessions,
		Trees:    repositories.Trees,
	}
	treeSvc := &service.TreeService{
		Trees:       repositories.Trees,
		Attachments: repositories.Attachments,
		Media:       mediaStore,
	}
	eventSvc := &service.EventService{Repo: repositories.Events, People: personSvc}
	attachSvc := &service.AttachmentService{Repo: repositories.Attachments, People: personSvc, Media: mediaStore}
	gedcomSvc := &service.GedcomService{Events: repositories.Events, People: personSvc, Relationships: relSvc}

	return &Server{
		Auth:        &AuthHandler{Auth: authSvc},
		Trees:       &TreeHandler{Trees: treeSvc},
		People:      &PeopleHandler{People: personSvc, Relationships: relSvc, Media: mediaStore},
		Events:      &EventHandler{Events: eventSvc},
		Attachments: &AttachmentHandler{Attachments: attachSvc},
		Gedcom:      &GedcomHandler{GEDCOM: gedcomSvc},
		Media:       mediaStore,
	}
}

func (s *Server) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	r.Post("/api/auth/register", s.Auth.Register)
	r.Post("/api/auth/login", s.Auth.Login)
	r.Post("/api/auth/logout", s.Auth.Logout)

	r.Group(func(r chi.Router) {
		r.Use(s.Auth.RequireAuth)
		r.Get("/api/auth/me", s.Auth.Me)
		r.Get("/api/trees", s.Trees.List)
		r.Post("/api/trees", s.Trees.Create)

		r.Route("/api/trees/{treeID}", func(r chi.Router) {
			r.Use(s.Auth.RequireTreeOwner)
			r.Get("/", s.Trees.Get)
			r.Patch("/", s.Trees.Patch)
			r.Delete("/", s.Trees.Delete)

			r.Get("/people", s.People.List)
			r.Post("/people", s.People.Create)
			r.Get("/people/{id}/context", s.People.Context)
			r.Get("/people/{id}/attachments", s.Attachments.List)
			r.Post("/people/{id}/attachments", s.Attachments.Upload)
			r.Get("/people/{id}/events", s.Events.ListByPerson)
			r.Post("/people/{id}/events", s.Events.Create)
			r.Get("/people/{id}", s.People.Get)
			r.Patch("/people/{id}", s.People.Patch)
			r.Delete("/people/{id}", s.People.Delete)
			r.Get("/relationships", s.People.ListRelationships)

			r.Get("/events/{id}", s.Events.Get)
			r.Patch("/events/{id}", s.Events.Patch)
			r.Delete("/events/{id}", s.Events.Delete)

			r.Post("/links/spouse", s.People.LinkSpouse)
			r.Post("/links/sibling", s.People.LinkSibling)
			r.Post("/links/mother-child", s.People.LinkMotherChild)
			r.Post("/links/father-child", s.People.LinkFatherChild)

			r.Delete("/links/spouse", s.People.UnlinkSpouse)
			r.Delete("/links/sibling", s.People.UnlinkSibling)
			r.Delete("/links/parent-child", s.People.UnlinkParentChild)
			r.Delete("/links/mother-child", s.People.UnlinkMotherChild)
			r.Delete("/links/father-child", s.People.UnlinkFatherChild)

			r.Get("/gedcom/export", s.Gedcom.Export)
			r.Post("/gedcom/import", s.Gedcom.Import)

			r.Get("/attachments/{id}/file", s.Attachments.ServeFile)
			r.Delete("/attachments/{id}", s.Attachments.Delete)
		})
	})

	return r
}
