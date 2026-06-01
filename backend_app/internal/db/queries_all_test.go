package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	qInsertUser            = `INSERT INTO users (id, username, password_hash, created_at) VALUES ($1, $2, $3, $4)`
	qGetUserByID           = `SELECT id, username, password_hash, created_at FROM users WHERE id = $1 LIMIT 1`
	qInsertSession         = `INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`
	qGetSession            = `SELECT user_id, expires_at FROM sessions WHERE token = $1 LIMIT 1`
	qDeleteSession         = `DELETE FROM sessions WHERE token = $1`
	qInsertFamilyTree      = `INSERT INTO family_trees (id, user_id, name, created_at) VALUES ($1, $2, $3, $4)`
	qListFamilyTreesByUser = `SELECT id, user_id, name, created_at FROM family_trees WHERE user_id = $1 ORDER BY created_at DESC, name`
	qGetFamilyTree         = `SELECT id, user_id, name, created_at FROM family_trees WHERE id = $1 LIMIT 1`
	qUpdateFamilyTreeName  = `UPDATE family_trees SET name = $1 WHERE id = $2`
	qDeleteFamilyTree      = `DELETE FROM family_trees WHERE id = $1`
)

func newMockRepositories(t *testing.T) (*Repositories, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock: %v", err)
		}
		_ = raw.Close()
	}
	return New(raw), mock, done
}

func TestQueries_InsertUser_GetUserByID(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	mock.ExpectExec(qInsertUser).
		WithArgs("u1", "bob", "hash", "2020-01-01T00:00:00Z").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Users.Insert(context.Background(), User{ID: "u1", Username: "bob", PasswordHash: "hash", CreatedAt: "2020-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(qGetUserByID).WithArgs("u1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).AddRow("u1", "bob", "hash", "2020-01-01T00:00:00Z"),
	)
	u, err := store.Users.GetByID(context.Background(), "u1")
	if err != nil || u.Username != "bob" {
		t.Fatal(u, err)
	}
}

func TestQueries_SessionCRUD(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	exp := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectExec(qInsertSession).WithArgs("tok", "u1", exp).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Sessions.Insert(context.Background(), "tok", "u1", exp); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(qGetSession).WithArgs("tok").WillReturnRows(
		sqlmock.NewRows([]string{"user_id", "expires_at"}).AddRow("u1", exp),
	)
	uid, gotExp, err := store.Sessions.Get(context.Background(), "tok")
	if err != nil || uid != "u1" || !gotExp.Equal(exp) {
		t.Fatal(uid, gotExp, err)
	}
	mock.ExpectExec(qDeleteSession).WithArgs("tok").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Sessions.Delete(context.Background(), "tok"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_FamilyTreeCRUD(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	ft := FamilyTree{ID: "t1", UserID: "u1", Name: "Tree", CreatedAt: "c1"}
	mock.ExpectExec(qInsertFamilyTree).WithArgs(ft.ID, ft.UserID, ft.Name, ft.CreatedAt).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Trees.Insert(context.Background(), ft); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(qListFamilyTreesByUser).WithArgs("u1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "Tree", "c1"),
	)
	list, err := store.Trees.ListByUser(context.Background(), "u1")
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "Tree", "c1"),
	)
	got, err := store.Trees.Get(context.Background(), "t1")
	if err != nil || got.Name != "Tree" {
		t.Fatal(got, err)
	}
	mock.ExpectExec(qUpdateFamilyTreeName).WithArgs("New", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Trees.UpdateName(context.Background(), "t1", "New"); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(qDeleteFamilyTree).WithArgs("t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Trees.Delete(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_UpdateDeletePerson(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	mock.ExpectExec(updatePerson).
		WithArgs("A", "B", 1, nil, nil, "", "", "p1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.People.Update(context.Background(), "t1", Person{ID: "p1", GivenName: "A", FamilyName: "B", Gender: 1}); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(deletePerson).WithArgs("p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.People.Delete(context.Background(), "t1", "p1"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_RelationshipExecs(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	mock.ExpectExec(insertRelationship).
		WithArgs("r1", "a", "b", 3).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Relationships.Insert(context.Background(), Relationship{ID: "r1", SourcePersonID: "a", TargetPersonID: "b", Type: 3}); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(deleteRelationship).WithArgs("r1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Relationships.Delete(context.Background(), "t1", "r1"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_Attachments(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	a := Attachment{
		ID: "a1", PersonID: "p1", OriginalName: "f.png", StoredRelativePath: "p1/x.png",
		MimeType: "image/png", Description: "d", CreatedAt: "c",
	}
	mock.ExpectExec(insertAttachment).
		WithArgs(a.ID, a.PersonID, a.OriginalName, a.StoredRelativePath, a.MimeType, a.Description, a.CreatedAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Attachments.Insert(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(listAttachmentsByPerson).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at"}).
			AddRow("a1", "p1", "f.png", "p1/x.png", "image/png", "d", "c"),
	)
	list, err := store.Attachments.ListByPerson(context.Background(), "t1", "p1")
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	mock.ExpectQuery(getAttachment).WithArgs("a1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at"}).
			AddRow("a1", "p1", "f.png", "p1/x.png", "image/png", "d", "c"),
	)
	got, err := store.Attachments.Get(context.Background(), "t1", "a1")
	if err != nil || got.ID != "a1" {
		t.Fatal(got, err)
	}
	mock.ExpectQuery(listAttachmentPathsForTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"stored_relative_path"}).AddRow("p1/x.png"),
	)
	paths, err := store.Attachments.ListAllPathsForTree(context.Background(), "t1")
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	mock.ExpectQuery(listAttachmentPathsByPerson).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"stored_relative_path"}).AddRow("p1/x.png"),
	)
	pp, err := store.Attachments.ListPathsByPerson(context.Background(), "t1", "p1")
	if err != nil || len(pp) != 1 {
		t.Fatal(pp, err)
	}
	mock.ExpectExec(deleteAttachment).WithArgs("a1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Attachments.Delete(context.Background(), "t1", "a1"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_Events(t *testing.T) {
	store, mock, done := newMockRepositories(t)
	defer done()
	e := Event{
		ID: "e1", PersonID: "p1", EventType: "BIRT", DateText: "2000-01-01",
		Place: "here", Notes: "n", CreatedAt: "c",
	}
	mock.ExpectExec(insertEvent).
		WithArgs(e.ID, e.PersonID, e.EventType, e.DateText, e.Place, e.Notes, e.CreatedAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Events.Insert(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	eventRow := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{
			"id", "person_id", "event_type", "date_text", "place", "notes", "created_at",
		}).AddRow("e1", "p1", "BIRT", "2000-01-01", "here", "n", "c")
	}
	mock.ExpectQuery(listEventsByPersonQ).WithArgs("p1", "t1").WillReturnRows(eventRow())
	list, err := store.Events.ListByPerson(context.Background(), "t1", "p1")
	if err != nil || len(list) != 1 {
		t.Fatalf("ListEventsByPerson: len=%d err=%v", len(list), err)
	}
	mock.ExpectQuery(listEventsByTreeQ).WithArgs("t1").WillReturnRows(eventRow())
	treeList, err := store.Events.ListByTree(context.Background(), "t1")
	if err != nil || len(treeList) != 1 {
		t.Fatalf("ListEventsByTree: len=%d err=%v", len(treeList), err)
	}
	mock.ExpectQuery(getEventQ).WithArgs("e1", "t1").WillReturnRows(eventRow())
	er, err := store.Events.Get(context.Background(), "t1", "e1")
	if err != nil || er.EventType != "BIRT" {
		t.Fatal(er, err)
	}
	mock.ExpectExec(updateEvent).
		WithArgs("DEAT", "2001-01-01", "there", "n2", "e1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	e2 := Event{ID: "e1", EventType: "DEAT", DateText: "2001-01-01", Place: "there", Notes: "n2"}
	if err := store.Events.Update(context.Background(), "t1", e2); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(deleteEvent).WithArgs("e1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Events.Delete(context.Background(), "t1", "e1"); err != nil {
		t.Fatal(err)
	}
}

func TestQueries_WithTx_delegates(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	mock.ExpectBegin()
	tx, err := raw.Begin()
	if err != nil {
		t.Fatal(err)
	}
	store := New(raw).WithTx(tx)
	mock.ExpectQuery(listPeople).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}),
	)
	if _, err := store.People.List(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
	mock.ExpectCommit()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
