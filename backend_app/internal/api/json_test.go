package api

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	type payload struct {
		N   int64 `json:"n"`
		Tag string `json:"tag"`
	}
	body := `{"n": 42, "tag": "x"}`
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	var p payload
	if err := readJSON(req, &p); err != nil {
		t.Fatal(err)
	}
	if p.N != 42 || p.Tag != "x" {
		t.Fatalf("%+v", p)
	}
}

func TestReadJSON_invalid(t *testing.T) {
	req := httptest.NewRequest("POST", "/", bytes.NewReader([]byte(`{`)))
	var v map[string]any
	if err := readJSON(req, &v); err == nil {
		t.Fatal("expected decode error")
	}
}
