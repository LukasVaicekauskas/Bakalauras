package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"familytree/backend/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, 201, map[string]int{"a": 1})
	if rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	var m map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || m["a"] != 1 {
		t.Fatal(err, rec.Body.String())
	}
}

func TestPeopleToJSON(t *testing.T) {
	pp := []db.Person{{ID: "1", GivenName: "A"}}
	out := peopleToJSON(pp)
	if len(out) != 1 || out[0].ID != "1" {
		t.Fatalf("%+v", out)
	}
}

func TestRoutes_health(t *testing.T) {
	raw, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	s := NewServer(db.New(raw), raw, nil)
	r := s.Routes()
	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var body struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !body.OK {
		t.Fatal(err, rec.Body.String())
	}
}
