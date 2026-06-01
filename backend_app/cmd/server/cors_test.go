package main

import (
	"strings"
	"testing"
)

func TestCorsAllowedOrigins_default(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	orig := corsAllowedOrigins()
	if len(orig) < 2 {
		t.Fatalf("expected default dev origins, got %v", orig)
	}
	for _, o := range orig {
		if !strings.HasPrefix(o, "http://") {
			t.Fatalf("unexpected %q", o)
		}
	}
}

func TestCorsAllowedOrigins_fromEnv(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", " https://a.example , ,https://b.example ")
	orig := corsAllowedOrigins()
	if len(orig) != 2 || orig[0] != "https://a.example" || orig[1] != "https://b.example" {
		t.Fatalf("%v", orig)
	}
}

func TestCorsAllowedOrigins_envOnlyWhitespaceFallsBack(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", " ,  \t ")
	orig := corsAllowedOrigins()
	if len(orig) < 2 {
		t.Fatalf("expected fallback defaults, got %v", orig)
	}
}
