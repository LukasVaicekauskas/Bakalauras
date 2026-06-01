package api

import (
	"net/http"

	"familytree/backend/internal/usermsg"
)

func writeNotFound(w http.ResponseWriter) {
	http.Error(w, usermsg.NotFound, http.StatusNotFound)
}
