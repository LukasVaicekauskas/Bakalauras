package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"
)

func TestWriteServiceError_mapping(t *testing.T) {
	cases := []struct {
		err  error
		code int
		body string
	}{
		{service.ErrNotFound, http.StatusNotFound, usermsg.NotFound},
		{service.ErrUsernameTaken, http.StatusConflict, usermsg.UsernameTaken},
		{service.ErrDuplicatePerson, http.StatusConflict, usermsg.DuplicatePerson},
		{service.ErrTreeNotEmpty, http.StatusConflict, usermsg.GedcomTreeNotEmpty},
		{service.ErrForbidden, http.StatusForbidden, usermsg.Forbidden},
		{service.ErrInvalidCredentials, http.StatusUnauthorized, usermsg.InvalidCredentials},
		{errors.New("custom bad request"), http.StatusBadRequest, "custom bad request"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		writeServiceError(rec, tc.err)
		if rec.Code != tc.code {
			t.Fatalf("%v: code %d want %d", tc.err, rec.Code, tc.code)
		}
		if rec.Body.String() != tc.body+"\n" {
			t.Fatalf("%v: body %q want %q", tc.err, rec.Body.String(), tc.body+"\n")
		}
	}
}

func TestWriteServiceError_nil(t *testing.T) {
	rec := httptest.NewRecorder()
	writeServiceError(rec, nil)
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func TestWriteInternalError(t *testing.T) {
	rec := httptest.NewRecorder()
	writeInternalError(rec, errors.New("db down"))
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "db down\n" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	rec2 := httptest.NewRecorder()
	writeInternalError(rec2, nil)
	if rec2.Code != 200 {
		t.Fatal(rec2.Code)
	}
}
