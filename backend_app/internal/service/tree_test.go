package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	qInsertFamilyTree = `INSERT INTO family_trees (id, user_id, name, created_at) VALUES ($1, $2, $3, $4)`
	qListFamilyTrees  = `SELECT id, user_id, name, created_at FROM family_trees WHERE user_id = $1 ORDER BY created_at DESC, name`
	qGetFamilyTree    = `SELECT id, user_id, name, created_at FROM family_trees WHERE id = $1 LIMIT 1`
	qUpdateTreeName   = `UPDATE family_trees SET name = $1 WHERE id = $2`
	qDeleteFamilyTree = `DELETE FROM family_trees WHERE id = $1`
	qListAttachPaths  = `
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE p.tree_id = $1`
)

func treeRow(id, userID, name, created string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow(id, userID, name, created)
}

func newTreeService(t *testing.T) (*TreeService, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	s := &TreeService{Trees: store.Trees, Attachments: store.Attachments}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return s, mock, done
}

func TestTreeService_ListByUser(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	mock.ExpectQuery(qListFamilyTrees).WithArgs("u1").WillReturnRows(
		treeRow("t1", "u1", "Tree A", "2020-01-01"),
	)
	list, err := s.ListByUser(context.Background(), "u1")
	if err != nil || len(list) != 1 || list[0].ID != "t1" || list[0].Name != "Tree A" {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestTreeService_Create_defaultName(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	mock.ExpectExec(qInsertFamilyTree).
		WithArgs(sqlmock.AnyArg(), "u1", usermsg.DefaultTreeName, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	got, err := s.Create(context.Background(), "u1", "  ")
	if err != nil || got.Name != usermsg.DefaultTreeName || got.ID == "" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestTreeService_Get_notFound(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnError(sql.ErrNoRows)
	_, err := s.Get(context.Background(), "t1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestTreeService_Rename_emptyName(t *testing.T) {
	s, _, done := newTreeService(t)
	defer done()
	_, err := s.Rename(context.Background(), "t1", " ")
	if err == nil || err.Error() != usermsg.NameRequired {
		t.Fatalf("%v", err)
	}
}

func TestTreeService_Rename_success(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	mock.ExpectExec(qUpdateTreeName).WithArgs("New", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(treeRow("t1", "u1", "New", "c"))
	got, err := s.Rename(context.Background(), "t1", "New")
	if err != nil || got.Name != "New" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestTreeService_Delete_withMedia(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	s.Media = &media.Store{Root: t.TempDir()}
	mock.ExpectQuery(qListAttachPaths).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"stored_relative_path"}).AddRow("p1/x.jpg"),
	)
	mock.ExpectExec(qDeleteFamilyTree).WithArgs("t1").WillReturnResult(sqlmock.NewResult(0, 1))
	paths, err := s.Delete(context.Background(), "t1")
	if err != nil || len(paths) != 1 || paths[0] != "p1/x.jpg" {
		t.Fatalf("%v %+v", err, paths)
	}
}

func TestTreeService_Delete_withoutMedia(t *testing.T) {
	s, mock, done := newTreeService(t)
	defer done()
	mock.ExpectExec(qDeleteFamilyTree).WithArgs("t1").WillReturnResult(sqlmock.NewResult(0, 1))
	paths, err := s.Delete(context.Background(), "t1")
	if err != nil || paths != nil {
		t.Fatalf("%v %+v", err, paths)
	}
}

func TestMapTreeErr(t *testing.T) {
	if !errors.Is(mapTreeErr(sql.ErrNoRows), ErrNotFound) {
		t.Fatal("no rows")
	}
	want := errors.New("other")
	if mapTreeErr(want) != want {
		t.Fatal("passthrough")
	}
}
