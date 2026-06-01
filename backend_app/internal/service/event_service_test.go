package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"familytree/backend/internal/db"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	qInsertEventSvc = `INSERT INTO events (id, person_id, event_type, date_text, place, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	qListEventsPerson = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.person_id = $1 AND p.tree_id = $2
ORDER BY LOWER(e.date_text), e.created_at`
	qGetEventSvc = `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.id = $1 AND p.tree_id = $2
LIMIT 1`
	qUpdateEventSvc = `
UPDATE events e SET event_type = $1, date_text = $2, place = $3, notes = $4
FROM people p
WHERE e.id = $5 AND e.person_id = p.id AND p.tree_id = $6`
	qDeleteEventSvc = `
DELETE FROM events e
USING people p
WHERE e.id = $1 AND e.person_id = p.id AND p.tree_id = $2`
)

func eventRow(id, personID, typ, date, place, notes, created string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow(id, personID, typ, date, place, notes, created)
}

func newEventService(t *testing.T) (*EventService, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	people := &PersonService{Repo: store.People}
	s := &EventService{Repo: store.Events, People: people}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return s, mock, done
}

func TestEventService_ListByPerson(t *testing.T) {
	s, mock, done := newEventService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListEventsPerson).WithArgs("p1", "t1").WillReturnRows(eventRow("e1", "p1", "BIRT", "", "", "", "now"))

	list, err := s.ListByPerson(context.Background(), "t1", "p1")
	if err != nil || len(list) != 1 || list[0].ID != "e1" {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestEventService_Get_notFound(t *testing.T) {
	s, mock, done := newEventService(t)
	defer done()
	mock.ExpectQuery(qGetEventSvc).WithArgs("e1", "t1").WillReturnError(sql.ErrNoRows)
	_, err := s.Get(context.Background(), "t1", "e1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestEventService_Create_requiresType(t *testing.T) {
	s, mock, done := newEventService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	_, err := s.Create(context.Background(), "t1", "p1", CreateEventInput{})
	if err == nil || err.Error() != usermsg.EventTypeRequired {
		t.Fatalf("%v", err)
	}
}

func TestEventService_Create_success(t *testing.T) {
	s, mock, done := newEventService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertEventSvc).
		WithArgs(sqlmock.AnyArg(), "p1", "NOTE", "", "", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetEventSvc).WithArgs(sqlmock.AnyArg(), "t1").
		WillReturnRows(eventRow("e1", "p1", "NOTE", "", "", "", "now"))

	ev, err := s.Create(context.Background(), "t1", "p1", CreateEventInput{EventType: "NOTE"})
	if err != nil || ev.EventType != "NOTE" {
		t.Fatalf("%+v %v", ev, err)
	}
}

func TestEventService_Patch_and_Delete(t *testing.T) {
	s, mock, done := newEventService(t)
	defer done()
	place := "Vilnius"
	mock.ExpectQuery(qGetEventSvc).WithArgs("e1", "t1").
		WillReturnRows(eventRow("e1", "p1", "NOTE", "", "", "", "now"))
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").
		WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qUpdateEventSvc).
		WithArgs("NOTE", "", "Vilnius", "", "e1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetEventSvc).WithArgs("e1", "t1").
		WillReturnRows(eventRow("e1", "p1", "NOTE", "", "Vilnius", "", "now"))

	ev, err := s.Patch(context.Background(), "t1", "e1", EventPatch{Place: &place})
	if err != nil || ev.Place != "Vilnius" {
		t.Fatalf("%+v %v", ev, err)
	}

	mock.ExpectQuery(qGetEventSvc).WithArgs("e1", "t1").
		WillReturnRows(eventRow("e1", "p1", "NOTE", "", "Vilnius", "", "now"))
	mock.ExpectExec(qDeleteEventSvc).WithArgs("e1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := s.Delete(context.Background(), "t1", "e1"); err != nil {
		t.Fatal(err)
	}
}
