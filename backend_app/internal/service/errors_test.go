package service

import (
	"errors"
	"testing"
)

func TestIsDuplicateKey(t *testing.T) {
	if isDuplicateKey(nil) {
		t.Fatal("nil")
	}
	if !isDuplicateKey(errors.New("UNIQUE constraint failed")) {
		t.Fatal("sqlite style")
	}
	if !isDuplicateKey(errors.New("duplicate key value violates unique constraint")) {
		t.Fatal("postgres style")
	}
	if !isDuplicateKey(errors.New("violates unique constraint")) {
		t.Fatal("unique substring")
	}
	if isDuplicateKey(errors.New("connection refused")) {
		t.Fatal("unrelated")
	}
}
