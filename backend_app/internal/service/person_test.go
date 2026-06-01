package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"familytree/backend/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
)

func newPerson(t *testing.T) (*PersonService, *sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	s := &PersonService{Repo: store.People, Attachments: store.Attachments, DB: raw}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return s, raw, mock, done
}

func TestInsert_generatesID(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()

	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "A", "B", 0, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.Insert(context.Background(), "t1", db.Person{GivenName: "A", FamilyName: "B"}); err != nil {
		t.Fatal(err)
	}
}

func TestGetPerson_notFound(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()

	mock.ExpectQuery(qGetPerson).
		WithArgs("p1", "t1").
		WillReturnError(sql.ErrNoRows)

	_, err := s.Get(context.Background(), "t1", "p1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v want ErrNotFound", err)
	}
}

func TestGetPerson_ok(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()

	mock.ExpectQuery(qGetPerson).
		WithArgs("p1", "t1").
		WillReturnRows(personRow("p1", "A", "B", 1, sql.NullString{}, sql.NullString{}, "", ""))

	p, err := s.Get(context.Background(), "t1", "p1")
	if err != nil {
		t.Fatal(err)
	}
	if p.GivenName != "A" || p.FamilyName != "B" {
		t.Fatalf("%+v", p)
	}
}

func TestListPeople(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()

	mock.ExpectQuery(qListPeople).
		WithArgs("t1").
		WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))

	list, err := s.List(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "p1" {
		t.Fatalf("%+v", list)
	}
}

func TestUpdatePerson(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()

	mock.ExpectExec(qUpdatePerson).
		WithArgs("A", "B", 0, nil, nil, "", "", "p1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := s.Update(context.Background(), "t1", db.Person{
		ID: "p1", GivenName: "A", FamilyName: "B", Gender: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeletePerson_withTx(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	g := &PersonService{Repo: store.People, Attachments: store.Attachments, DB: raw}
	mock.ExpectBegin()
	mock.ExpectExec(qDeletePerson).WithArgs("p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := g.Delete(context.Background(), "t1", "p1"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
}

func TestDeletePerson_txRollback_onDeletePerson(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	g := &PersonService{Repo: store.People, Attachments: store.Attachments, DB: raw}
	mock.ExpectBegin()
	mock.ExpectExec(qDeletePerson).WithArgs("p1", "t1").WillReturnError(errors.New("delete person failed"))
	mock.ExpectRollback()

	if err := g.Delete(context.Background(), "t1", "p1"); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
}

func TestOptionalNullDate(t *testing.T) {
	if optionalNullDate(nil).Valid || optionalNullDate(ptr("")).Valid {
		t.Fatal("nil/empty")
	}
	ns := optionalNullDate(ptr("1990-01-01"))
	if !ns.Valid || ns.String != "1990-01-01" {
		t.Fatal(ns)
	}
}

func ptr(s string) *string { return &s }

func TestPersonService_Create_and_Patch(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()
	mock.ExpectExec(qCreatePerson).
		WithArgs("t1", sqlmock.AnyArg(), "Ann", "Lee", 1, sqlmock.AnyArg(), sqlmock.AnyArg(), "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetPerson).WithArgs(sqlmock.AnyArg(), "t1").
		WillReturnRows(personRow("p-new", "Ann", "Lee", 1, sql.NullString{}, sql.NullString{}, "", ""))

	p, err := s.Create(context.Background(), "t1", CreatePersonInput{GivenName: "Ann", FamilyName: "Lee", Gender: 1})
	if err != nil || p.GivenName != "Ann" {
		t.Fatalf("%+v %v", p, err)
	}

	gn := "Anne"
	mock.ExpectQuery(qGetPerson).WithArgs("p-new", "t1").
		WillReturnRows(personRow("p-new", "Ann", "Lee", 1, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qUpdatePerson).
		WithArgs("Anne", "Lee", 1, nil, nil, "", "", "p-new", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetPerson).WithArgs("p-new", "t1").
		WillReturnRows(personRow("p-new", "Anne", "Lee", 1, sql.NullString{}, sql.NullString{}, "", ""))

	p, err = s.Patch(context.Background(), "t1", "p-new", PersonPatch{GivenName: &gn})
	if err != nil || p.GivenName != "Anne" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestPersonService_AttachmentPaths(t *testing.T) {
	s, _, mock, done := newPerson(t)
	defer done()
	mock.ExpectQuery(qListAttachPathsPerson).
		WithArgs("p1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{"stored_relative_path"}).AddRow("p1/a.jpg"))
	paths, err := s.AttachmentPaths(context.Background(), "t1", "p1")
	if err != nil || len(paths) != 1 || paths[0] != "p1/a.jpg" {
		t.Fatalf("%v %+v", err, paths)
	}
}

func TestDeletePerson_withoutTx(t *testing.T) {
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	g := &PersonService{Repo: store.People, Attachments: store.Attachments, DB: nil}
	mock.ExpectExec(qDeletePerson).WithArgs("p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.Delete(context.Background(), "t1", "p1"); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
}
