package db

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newRepositories(t *testing.T) (*Repositories, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
		_ = raw.Close()
	}
	return New(raw), mock, done
}

func personRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow("p1", "Ann", "Bee", 1, nil, nil, "", "")
}

func TestPersonRepository_List(t *testing.T) {
	store, mock, done := newRepositories(t)
	defer done()
	mock.ExpectQuery(listPeople).WithArgs("tree1").WillReturnRows(personRows())
	list, err := store.People.List(context.Background(), "tree1")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].GivenName != "Ann" {
		t.Fatalf("%+v", list)
	}
}

func TestRelationshipRepository_List_emptyBecomesSlice(t *testing.T) {
	store, mock, done := newRepositories(t)
	defer done()
	mock.ExpectQuery(listRelationships).WithArgs("tree1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	rels, err := store.Relationships.List(context.Background(), "tree1")
	if err != nil {
		t.Fatal(err)
	}
	if rels == nil {
		t.Fatal("List should return non-nil empty slice")
	}
}

func TestPersonRepository_Get(t *testing.T) {
	store, mock, done := newRepositories(t)
	defer done()
	mock.ExpectQuery(getPerson).WithArgs("p1", "tree1").WillReturnRows(personRows())
	p, err := store.People.Get(context.Background(), "tree1", "p1")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "p1" {
		t.Fatal(p)
	}
}

func TestPersonRepository_Create_nullDates(t *testing.T) {
	store, mock, done := newRepositories(t)
	defer done()
	mock.ExpectExec(createPerson).
		WithArgs("tree1", "p1", "A", "B", 0, nil, nil, "", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	err := store.People.Create(context.Background(), "tree1", Person{
		ID: "p1", GivenName: "A", FamilyName: "B", Gender: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserRepository_GetByUsername(t *testing.T) {
	store, mock, done := newRepositories(t)
	defer done()
	mock.ExpectQuery(`SELECT id, username, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`).
		WithArgs("alice").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).
			AddRow("u1", "Alice", "hash", "2020-01-01T00:00:00Z"))
	u, err := store.Users.GetByUsername(context.Background(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != "u1" || u.Username != "Alice" {
		t.Fatal(u)
	}
}
