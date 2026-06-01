package db

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNew(t *testing.T) {
	raw, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	repositories := New(raw)
	if repositories == nil || repositories.People == nil {
		t.Fatal("expected non-nil repositories")
	}
}

func TestPersonToJSON_nullDates(t *testing.T) {
	p := Person{ID: "1", GivenName: "A", FamilyName: "B", Gender: 0, Notes: "n", PhotoPath: "p"}
	j := PersonToJSON(p)
	if j.BirthDate != nil || j.DeathDate != nil {
		t.Fatalf("expected nil dates, got birth=%v death=%v", j.BirthDate, j.DeathDate)
	}
	s := "2000-01-01T00:00:00Z"
	p.BirthDate = sql.NullString{String: s, Valid: true}
	p.DeathDate = sql.NullString{String: s, Valid: true}
	j = PersonToJSON(p)
	if j.BirthDate == nil || *j.BirthDate != s {
		t.Fatal("birth date")
	}
	if j.DeathDate == nil || *j.DeathDate != s {
		t.Fatal("death date")
	}
}
