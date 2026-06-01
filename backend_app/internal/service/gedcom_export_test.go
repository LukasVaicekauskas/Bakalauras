package service

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"familytree/backend/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestExport_emptyTree(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	store := db.New(raw)
	svc := &GedcomService{Events: store.Events, People: &PersonService{Repo: store.People, Attachments: store.Attachments, DB: raw}, Relationships: &RelationshipService{Relationships: store.Relationships, People: store.People}}

	mock.ExpectQuery(`
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE tree_id = $1
ORDER BY family_name, given_name`).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}),
	)
	mock.ExpectQuery(`
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	mock.ExpectQuery(`
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE p.tree_id = $1
ORDER BY e.person_id, LOWER(e.event_type), LOWER(e.date_text), e.created_at`).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "person_id", "event_type", "date_text", "place", "notes", "created_at"}),
	)

	var buf bytes.Buffer
	if err := svc.Export(context.Background(), "t1", &buf); err != nil {
		t.Fatal(err)
	}
	if buf.Len() < 50 || !strings.Contains(buf.String(), "HEAD") {
		out := buf.String()
		if len(out) > 200 {
			out = out[:200]
		}
		t.Fatalf("unexpected gedcom output: %q", out)
	}
}

func TestFirstEventOfType(t *testing.T) {
	rows := []db.Event{
		{ID: "1", EventType: "CHR", DateText: "x"},
		{ID: "2", EventType: "MARR", DateText: "y"},
	}
	if r := firstEventOfType(rows, nil, "MARR"); r == nil || r.ID != "2" {
		t.Fatal(r)
	}
	if r := firstEventOfType(nil, rows, "MARR"); r == nil || r.ID != "2" {
		t.Fatal(r)
	}
	if r := firstEventOfType(nil, nil, "MARR"); r != nil {
		t.Fatal(r)
	}
}
