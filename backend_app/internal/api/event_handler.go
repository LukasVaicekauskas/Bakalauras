package api

import (
	"errors"
	"net/http"

	"familytree/backend/internal/db"
	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

type EventHandler struct {
	Events *service.EventService
}

type eventJSON struct {
	ID        string `json:"id"`
	PersonID  string `json:"person_id"`
	EventType string `json:"event_type"`
	DateText  string `json:"date_text"`
	Place     string `json:"place"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"created_at"`
}

func eventToJSON(e db.Event) eventJSON {
	return eventJSON{
		ID: e.ID, PersonID: e.PersonID, EventType: e.EventType,
		DateText: e.DateText, Place: e.Place, Notes: e.Notes, CreatedAt: e.CreatedAt,
	}
}

func (h *EventHandler) ListByPerson(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	personID := chi.URLParam(r, "id")
	rows, err := h.Events.ListByPerson(r.Context(), treeID, personID)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	out := make([]eventJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, eventToJSON(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *EventHandler) Create(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	personID := chi.URLParam(r, "id")
	var body service.CreateEventInput

	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	row, err := h.Events.Create(r.Context(), treeID, personID, body)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, eventToJSON(row))
}

func (h *EventHandler) Get(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	row, err := h.Events.Get(r.Context(), treeID, id)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, eventToJSON(row))
}

func (h *EventHandler) Patch(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	var body struct {
		EventType *string `json:"event_type"`
		DateText  *string `json:"date_text"`
		Place     *string `json:"place"`
		Notes     *string `json:"notes"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	row, err := h.Events.Patch(r.Context(), treeID, id, service.EventPatch{
		EventType: body.EventType, DateText: body.DateText, Place: body.Place, Notes: body.Notes,
	})
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, eventToJSON(row))
}

func (h *EventHandler) Delete(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	if err := h.Events.Delete(r.Context(), treeID, id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeNotFound(w)
			return
		}
		writeInternalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
