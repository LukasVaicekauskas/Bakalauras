package api

import (
	"errors"
	"net/http"

	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/go-chi/chi/v5"
)

const sessionCookieName = "ft_session"

type AuthHandler struct {
	Auth *service.AuthService
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Login          string `json:"login"`
		Password       string `json:"password"`
		PasswordRepeat string `json:"password_repeat"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	profile, err := h.Auth.Register(r.Context(), service.RegisterInput{
		Login: body.Login, Password: body.Password, PasswordRepeat: body.PasswordRepeat,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if !h.setSessionCookie(w, r, profile.ID) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": profile.ID, "username": profile.Username})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		http.Error(w, usermsg.InvalidJSON, http.StatusBadRequest)
		return
	}
	profile, err := h.Auth.Login(r.Context(), body.Login, body.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			http.Error(w, usermsg.InvalidCredentials, http.StatusUnauthorized)
			return
		}
		writeInternalError(w, err)
		return
	}
	if !h.setSessionCookie(w, r, profile.ID) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": profile.ID, "username": profile.Username})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err == nil && c.Value != "" {
		_ = h.Auth.Logout(r.Context(), c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/",
		MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
		return
	}
	profile, err := h.Auth.GetUser(r.Context(), uid)
	if err != nil {
		http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": profile.ID, "username": profile.Username})
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, r *http.Request, userID string) bool {
	token, _, err := h.Auth.NewSession(r.Context(), userID)
	if err != nil {
		writeInternalError(w, err)
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/",
		MaxAge:   int(service.SessionDuration.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	return true
}

func (h *AuthHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookieName)
		if err != nil || c.Value == "" {
			http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
			return
		}
		uid, err := h.Auth.ValidateSession(r.Context(), c.Value)
		if err != nil {
			if errors.Is(err, service.ErrInvalidCredentials) {
				http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
				return
			}
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(withUserID(r.Context(), uid)))
	})
}

func (h *AuthHandler) RequireTreeOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := userIDFrom(r.Context())
		if !ok {
			http.Error(w, usermsg.Unauthorized, http.StatusUnauthorized)
			return
		}
		treeID := chi.URLParam(r, "treeID")
		if treeID == "" {
			http.Error(w, usermsg.MissingTree, http.StatusBadRequest)
			return
		}
		if err := h.Auth.EnsureTreeOwner(r.Context(), uid, treeID); err != nil {
			if errors.Is(err, service.ErrNotFound) {
				writeNotFound(w)
				return
			}
			if errors.Is(err, service.ErrForbidden) {
				http.Error(w, usermsg.Forbidden, http.StatusForbidden)
				return
			}
			writeInternalError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(withTreeID(r.Context(), treeID)))
	})
}
