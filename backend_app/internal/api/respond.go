package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeNotFound(w)
	case errors.Is(err, service.ErrUsernameTaken),
		errors.Is(err, service.ErrDuplicatePerson),
		errors.Is(err, service.ErrTreeNotEmpty):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrForbidden):
		http.Error(w, usermsg.Forbidden, http.StatusForbidden)
	case errors.Is(err, service.ErrInvalidCredentials):
		http.Error(w, usermsg.InvalidCredentials, http.StatusUnauthorized)
	default:
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func writeInternalError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
