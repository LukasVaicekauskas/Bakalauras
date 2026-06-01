package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

type GedcomHandler struct {
	GEDCOM *service.GedcomService
}

func (h *GedcomHandler) Export(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	var buf bytes.Buffer
	if err := h.GEDCOM.Export(r.Context(), treeID, &buf); err != nil {
		writeInternalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="familytree.ged"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (h *GedcomHandler) Import(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, usermsg.ReadBody, http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, usermsg.EmptyBody, http.StatusBadRequest)
		return
	}
	st, err := h.GEDCOM.Import(r.Context(), treeID, data)
	if errors.Is(err, service.ErrTreeNotEmpty) {
		http.Error(w, usermsg.GedcomTreeNotEmpty, http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
