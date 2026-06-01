package api

import (
	"errors"
	"net/http"

	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

type TreeHandler struct {
	Trees *service.TreeService
}

type treeJSON struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func treeToJSON(t service.TreeSummary) treeJSON {
	return treeJSON{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt}
}

func (h *TreeHandler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
		return
	}
	list, err := h.Trees.ListByUser(r.Context(), uid)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	out := make([]treeJSON, 0, len(list))
	for _, t := range list {
		out = append(out, treeToJSON(t))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *TreeHandler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	t, err := h.Trees.Create(r.Context(), uid, body.Name)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, treeToJSON(t))
}

func (h *TreeHandler) Get(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	t, err := h.Trees.Get(r.Context(), treeID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeNotFound(w)
			return
		}
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, treeToJSON(t))
}

func (h *TreeHandler) Patch(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	t, err := h.Trees.Rename(r.Context(), treeID, body.Name)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeNotFound(w)
			return
		}
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, treeToJSON(t))
}

func (h *TreeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	paths, err := h.Trees.Delete(r.Context(), treeID)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if h.Trees.Media != nil {
		for _, p := range paths {
			_ = h.Trees.Media.Remove(p)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
