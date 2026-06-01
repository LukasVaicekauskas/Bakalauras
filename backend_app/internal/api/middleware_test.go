package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLimitRequestBody_passThroughGet(t *testing.T) {
	called := false
	h := LimitRequestBody(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !called {
		t.Fatal("next not called")
	}
}

func TestLimitRequestBody_defaultPostCap(t *testing.T) {
	h := LimitRequestBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		if err == nil {
			http.Error(w, "expected read error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	body := bytes.Repeat([]byte("a"), (1<<20)+100)
	req := httptest.NewRequest(http.MethodPost, "/api/trees/t1/people", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d body %q", rec.Code, rec.Body.String())
	}
}

func TestLimitRequestBody_gedcomImportLargerCap(t *testing.T) {
	h := LimitRequestBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if n < 2*1024*1024 {
			http.Error(w, "short read", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	body := bytes.Repeat([]byte("b"), 2*1024*1024)
	req := httptest.NewRequest(http.MethodPost, "/api/trees/t1/gedcom/import", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
}
