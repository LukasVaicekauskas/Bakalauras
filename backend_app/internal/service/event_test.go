package service

import (
	"database/sql"
	"testing"
	"time"

	"familytree/backend/internal/db"
)

func TestValidateEventDateText(t *testing.T) {
	if validateEventDateText("") != nil || validateEventDateText("  ") != nil {
		t.Fatal("empty ok")
	}
	if err := validateEventDateText("2000-13-40"); err == nil {
		t.Fatal("bad date")
	}
	if err := validateEventDateText("2000-01-15"); err != nil {
		t.Fatal(err)
	}
}

func TestParsePersonRFC3339DateToUTCDate(t *testing.T) {
	d, err := parsePersonRFC3339DateToUTCDate(sql.NullString{})
	if err != nil || d != nil {
		t.Fatal(d, err)
	}
	ns := sql.NullString{String: "1990-06-15T14:30:00Z", Valid: true}
	d, err = parsePersonRFC3339DateToUTCDate(ns)
	if err != nil || d == nil || d.UTC().Format("2006-01-02") != "1990-06-15" {
		t.Fatal(d, err)
	}
}

func TestYearsOldOnUTCDate(t *testing.T) {
	b := time.Date(1990, 6, 15, 0, 0, 0, 0, time.UTC)
	on := time.Date(2008, 6, 10, 0, 0, 0, 0, time.UTC)
	if yearsOldOnUTCDate(b, on) != 17 {
		t.Fatal(yearsOldOnUTCDate(b, on))
	}
}

func TestValidateEventDateLogic(t *testing.T) {
	birth := "1990-01-01T00:00:00Z"
	death := "2020-01-01T00:00:00Z"
	p := db.Person{
		BirthDate: sql.NullString{String: birth, Valid: true},
		DeathDate: sql.NullString{String: death, Valid: true},
	}
	if err := validateEventDateLogic("MARR", "2008-06-01", p); err != nil {
		t.Fatal(err)
	}
	if err := validateEventDateLogic("MARR", "2007-06-01", p); err == nil {
		t.Fatal("marriage before 18")
	}
	if err := validateEventDateLogic("DEAT", "1980-01-01", p); err == nil {
		t.Fatal("death before birth")
	}
	if err := validateEventDateLogic("BIRT", "2025-01-01", p); err == nil {
		t.Fatal("birth after death")
	}
}
