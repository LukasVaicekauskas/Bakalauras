package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
)

func TestReqEvents_chiParams(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(reqEvents(t, "t1", "id", "s1").Context())
	if chi.URLParam(r, "treeID") != "t1" || chi.URLParam(r, "id") != "s1" {
		t.Fatalf("treeID=%q id=%q", chi.URLParam(r, "treeID"), chi.URLParam(r, "id"))
	}
}

func reqEvents(t *testing.T, treeID string, kv ...string) *http.Request {
	t.Helper()
	rc := chi.NewRouteContext()
	rc.URLParams.Add("treeID", treeID)
	for i := 0; i+1 < len(kv); i += 2 {
		rc.URLParams.Add(kv[i], kv[i+1])
	}
	ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rc)
	return httptest.NewRequest("GET", "/", nil).WithContext(ctx)
}

func TestListPeopleEvents_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	row := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-01", "", "", "c")
	mock.ExpectQuery(dbListEventsByPersonJoin()).WithArgs("p1", "t1").WillReturnRows(row)
	rec := httptest.NewRecorder()
	s.Events.ListByPerson(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func dbListEventsByPersonJoin() string {
	return `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.person_id = $1 AND p.tree_id = $2
ORDER BY LOWER(e.date_text), e.created_at`
}

func TestCreatePersonEvent_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	mock.ExpectExec(dbInsertEvent()).WithArgs(sqlmock.AnyArg(), "p1", "BIRT", "2000-01-01", "", "", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	row := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-01", "", "", "c")
	mock.ExpectQuery(dbGetEventJoin()).WithArgs(sqlmock.AnyArg(), "t1").WillReturnRows(row)
	body := map[string]string{"event_type": "BIRT", "date_text": "2000-01-01"}
	b, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	s.Events.Create(rec, httptest.NewRequest("POST", "/", bytes.NewReader(b)).WithContext(reqEvents(t, "t1", "id", "p1").Context()))
	if rec.Code != 201 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func dbInsertEvent() string {
	return `INSERT INTO events (id, person_id, event_type, date_text, place, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
}

func TestGetEvent_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	row := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-01", "", "", "c")
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnRows(row)
	rec := httptest.NewRecorder()
	s.Events.Get(rec, reqEvents(t, "t1", "id", "e1"))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func dbGetEventJoin() string {
	return `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE e.id = $1 AND p.tree_id = $2
LIMIT 1`
}

func TestPatchEvent_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	row := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-01", "", "", "c")
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnRows(row)
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	mock.ExpectExec(dbUpdateEvent()).WithArgs("BIRT", "2000-01-02", "", "", "e1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	row2 := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-02", "", "", "c")
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnRows(row2)
	body := `{"date_text":"2000-01-02"}`
	rec := httptest.NewRecorder()
	s.Events.Patch(rec, httptest.NewRequest("PATCH", "/", strings.NewReader(body)).WithContext(reqEvents(t, "t1", "id", "e1").Context()))
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func dbUpdateEvent() string {
	return `
UPDATE events e SET event_type = $1, date_text = $2, place = $3, notes = $4
FROM people p
WHERE e.id = $5 AND e.person_id = p.id AND p.tree_id = $6`
}

func TestDeleteEvent_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	row := sqlmock.NewRows([]string{
		"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
	}).AddRow("e1", "p1", "BIRT", "2000-01-01", "", "", "c")
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnRows(row)
	mock.ExpectExec(`
DELETE FROM events e
USING people p
WHERE e.id = $1 AND e.person_id = p.id AND p.tree_id = $2`).WithArgs("e1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	rec := httptest.NewRecorder()
	s.Events.Delete(rec, reqEvents(t, "t1", "id", "e1"))
	if rec.Code != 204 {
		t.Fatal(rec.Code)
	}
}

func TestPersonContext_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	q := `
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`
	for range 6 {
		mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(
			sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
		)
	}
	rec := httptest.NewRecorder()
	s.People.Context(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestDeletePerson_handler_noMedia(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM people WHERE id = $1 AND tree_id = $2`).WithArgs("p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	rec := httptest.NewRecorder()
	s.People.Delete(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != 204 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestPatchPerson_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	mock.ExpectExec(dbUpdatePerson()).WithArgs("A2", "B", 0, nil, nil, "", "", "p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A2", "B", 0, nil, nil, "", ""),
	)
	body := `{"given_name":"A2"}`
	rec := httptest.NewRecorder()
	s.People.Patch(rec, httptest.NewRequest("PATCH", "/", strings.NewReader(body)).WithContext(reqEvents(t, "t1", "id", "p1").Context()))
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func dbUpdatePerson() string {
	return `
UPDATE people
SET given_name = $1, family_name = $2, gender = $3, birth_date = $4, death_date = $5, notes = $6, photo_path = $7
WHERE id = $8 AND tree_id = $9`
}
