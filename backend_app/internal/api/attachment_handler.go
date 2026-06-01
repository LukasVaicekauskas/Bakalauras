package api

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"familytree/backend/internal/db"
	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

const maxMultipartOverhead = 1 << 20

type AttachmentHandler struct {
	Attachments *service.AttachmentService
}

type AttachmentJSON struct {
	ID           string `json:"id"`
	PersonID     string `json:"person_id"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	Description  string `json:"description"`
	CreatedAt    string `json:"created_at"`
	URL          string `json:"url"`
}

func attachmentFileURL(treeID, id string) string {
	return "/api/trees/" + treeID + "/attachments/" + id + "/file"
}

func escapeFilename(s string) string {
	return strings.ReplaceAll(s, `"`, `'`)
}

func toAttachmentJSON(treeID string, a db.Attachment) AttachmentJSON {
	return AttachmentJSON{
		ID: a.ID, PersonID: a.PersonID, OriginalName: a.OriginalName,
		MimeType: a.MimeType, Description: a.Description, CreatedAt: a.CreatedAt,
		URL: attachmentFileURL(treeID, a.ID),
	}
}

func (h *AttachmentHandler) List(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	personID := chi.URLParam(r, "id")
	list, err := h.Attachments.ListByPerson(r.Context(), treeID, personID)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	out := make([]AttachmentJSON, 0, len(list))
	for _, a := range list {
		out = append(out, toAttachmentJSON(treeID, a))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *AttachmentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if h.Attachments.Media == nil {
		http.Error(w, usermsg.MediaNotConfigured, http.StatusServiceUnavailable)
		return
	}
	treeID := chi.URLParam(r, "treeID")
	personID := chi.URLParam(r, "id")
	if err := r.ParseMultipartForm(service.MaxAttachmentBytes + maxMultipartOverhead); err != nil {
		http.Error(w, usermsg.MultipartParseFailed, http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, usermsg.MissingFileField, http.StatusBadRequest)
		return
	}
	defer file.Close()

	payload, err := service.ReadLimited(file, service.MaxAttachmentBytes)
	if err != nil {
		if err.Error() == usermsg.FileTooLarge {
			http.Error(w, usermsg.FileTooLarge, http.StatusBadRequest)
			return
		}
		http.Error(w, usermsg.ReadFile, http.StatusBadRequest)
		return
	}

	a, err := h.Attachments.Upload(r.Context(), treeID, personID, service.UploadAttachmentInput{
		Filename:    header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		Payload:     payload,
		Description: r.FormValue("description"),
	})
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		if err.Error() == usermsg.MediaNotConfigured {
			http.Error(w, usermsg.MediaNotConfigured, http.StatusServiceUnavailable)
			return
		}
		if err.Error() == usermsg.UnsupportedFileType {
			http.Error(w, usermsg.UnsupportedFileType, http.StatusUnsupportedMediaType)
			return
		}
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAttachmentJSON(treeID, a))
}

func (h *AttachmentHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	a, err := h.Attachments.Get(r.Context(), treeID, id)
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	abs, err := h.Attachments.FilePath(a.StoredRelativePath)
	if err != nil {
		if err.Error() == usermsg.MediaNotConfigured {
			http.Error(w, usermsg.MediaNotConfigured, http.StatusServiceUnavailable)
			return
		}
		writeServiceError(w, err)
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		if os.IsNotExist(err) {
			writeNotFound(w)
			return
		}
		writeInternalError(w, err)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeInternalError(w, err)
		return
	}
	ct := strings.TrimSpace(a.MimeType)
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", `inline; filename="`+escapeFilename(a.OriginalName)+`"`)
	http.ServeContent(w, r, a.OriginalName, st.ModTime(), f)
}

func (h *AttachmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	treeID := chi.URLParam(r, "treeID")
	id := chi.URLParam(r, "id")
	storedPath, err := h.Attachments.Delete(r.Context(), treeID, id, attachmentFileURL(treeID, id))
	if errors.Is(err, service.ErrNotFound) {
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if h.Attachments.Media != nil && storedPath != "" {
		_ = h.Attachments.Media.Remove(storedPath)
	}
	w.WriteHeader(http.StatusNoContent)
}
