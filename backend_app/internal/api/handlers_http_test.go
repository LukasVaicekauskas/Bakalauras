package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	qInsertUserAPI = `INSERT INTO users (id, username, password_hash, created_at) VALUES ($1, $2, $3, $4)`
	qGetUserByID   = `SELECT id, username, password_hash, created_at FROM users WHERE id = $1 LIMIT 1`
	qInsertSession = `INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`
	qGetSession    = `SELECT user_id, expires_at FROM sessions WHERE token = $1 LIMIT 1`
	qDeleteSession = `DELETE FROM sessions WHERE token = $1`

	qInsertFamilyTreeAPI     = `INSERT INTO family_trees (id, user_id, name, created_at) VALUES ($1, $2, $3, $4)`
	qListFamilyTreesByUser   = `SELECT id, user_id, name, created_at FROM family_trees WHERE user_id = $1 ORDER BY created_at DESC, name`
	qGetFamilyTree           = `SELECT id, user_id, name, created_at FROM family_trees WHERE id = $1 LIMIT 1`
	qUpdateFamilyTreeName    = `UPDATE family_trees SET name = $1 WHERE id = $2`
	qDeleteFamilyTree        = `DELETE FROM family_trees WHERE id = $1`
	qListAttachmentPathsTree = `
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE p.tree_id = $1`
)

func chiReq(t *testing.T, method, path string, body io.Reader, urlKeys ...string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, path, body)
	if len(urlKeys)%2 != 0 {
		t.Fatal("urlKeys must be key,value pairs")
	}
	rc := chi.NewRouteContext()
	for i := 0; i < len(urlKeys); i += 2 {
		rc.URLParams.Add(urlKeys[i], urlKeys[i+1])
	}
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rc))
}

func newServerWithDB(t *testing.T) (*Server, sqlmock.Sqlmock, *sql.DB, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(raw)
	s := NewServer(q, raw, nil)
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock: %v", err)
		}
		_ = raw.Close()
	}
	return s, mock, raw, done
}

func TestRegister_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qInsertUserAPI).
		WithArgs(sqlmock.AnyArg(), "newuser", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertSession).WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"login":"newuser","password":"password123","password_repeat":"password123"}`
	rec := httptest.NewRecorder()
	s.Auth.Register(rec, httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRegister_invalidUsername(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	body := `{"login":"ab","password":"password123","password_repeat":"password123"}`
	rec := httptest.NewRecorder()
	s.Auth.Register(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestLogin_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	hash, err := bcrypt.GenerateFromPassword([]byte("secretpass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(`SELECT id, username, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`).
		WithArgs("alice").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).
			AddRow("u1", "alice", string(hash), "2020-01-01T00:00:00Z"))
	mock.ExpectExec(qInsertSession).WithArgs(sqlmock.AnyArg(), "u1", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"login":"alice","password":"secretpass"}`
	rec := httptest.NewRecorder()
	s.Auth.Login(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLogin_badPassword(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	hash, _ := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	mock.ExpectQuery(`SELECT id, username, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`).
		WithArgs("alice").
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).
			AddRow("u1", "alice", string(hash), "2020-01-01T00:00:00Z"))
	rec := httptest.NewRecorder()
	s.Auth.Login(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"login":"alice","password":"wrong"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestMe_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetUserByID).WithArgs("u1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).AddRow("u1", "alice", "h", "c"),
	)
	rec := httptest.NewRecorder()
	ctx := withUserID(context.Background(), "u1")
	s.Auth.Me(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestLogout_withCookie(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qDeleteSession).WithArgs("tok").WillReturnResult(sqlmock.NewResult(0, 1))
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok"})
	rec := httptest.NewRecorder()
	s.Auth.Logout(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
}

func TestRequireAuth_missingCookie(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	h := s.Auth.RequireAuth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestRequireAuth_expiredSession(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	past := time.Now().Add(-time.Hour)
	mock.ExpectQuery(qGetSession).WithArgs("tok").WillReturnRows(
		sqlmock.NewRows([]string{"user_id", "expires_at"}).AddRow("u1", past),
	)
	mock.ExpectExec(qDeleteSession).WithArgs("tok").WillReturnResult(sqlmock.NewResult(0, 1))
	h := s.Auth.RequireAuth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "sesija pasibaigė") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestRequireAuth_ok(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	fut := time.Now().Add(time.Hour)
	mock.ExpectQuery(qGetSession).WithArgs("tok").WillReturnRows(
		sqlmock.NewRows([]string{"user_id", "expires_at"}).AddRow("u1", fut),
	)
	var saw bool
	h := s.Auth.RequireAuth(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		uid, ok := userIDFrom(r.Context())
		saw = ok && uid == "u1"
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok"})
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !saw {
		t.Fatal("middleware did not set user")
	}
}

func reqWithUserAndTreeID(t *testing.T, uid, treeID string) *http.Request {
	t.Helper()
	ctx := withUserID(context.Background(), uid)
	rc := chi.NewRouteContext()
	rc.URLParams.Add("treeID", treeID)
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rc)
	return httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
}

func TestRequireTreeOwner_forbidden(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "other", "T", "c"),
	)
	h := s.Auth.RequireTreeOwner(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqWithUserAndTreeID(t, "u1", "t1"))
	if rec.Code != http.StatusForbidden {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestRequireTreeOwner_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnError(sql.ErrNoRows)
	h := s.Auth.RequireTreeOwner(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqWithUserAndTreeID(t, "u1", "t1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestListPeople_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbListPeople()).WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	rec := httptest.NewRecorder()
	s.People.List(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func dbListPeople() string {
	return `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE tree_id = $1
ORDER BY family_name, given_name`
}

func TestGetPerson_handler_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.People.Get(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "p1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func dbGetPerson() string {
	return `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE id = $1 AND tree_id = $2 LIMIT 1`
}

func TestCreatePerson_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(dbCreatePerson()).WithArgs("t1", sqlmock.AnyArg(), "A", "B", 0, nil, nil, "", "").WillReturnResult(sqlmock.NewResult(0, 1))
	id := "fixed-id"
	body, _ := json.Marshal(map[string]any{"id": id, "given_name": "A", "family_name": "B", "gender": 0})
	mock.ExpectQuery(dbGetPerson()).WithArgs(id, "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow(id, "A", "B", 0, nil, nil, "", ""),
	)
	rec := httptest.NewRecorder()
	s.People.Create(rec, chiReq(t, http.MethodPost, "/", bytes.NewReader(body), "treeID", "t1"))
	if rec.Code != http.StatusCreated {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func dbCreatePerson() string {
	return `
INSERT INTO people (tree_id, id, given_name, family_name, gender, birth_date, death_date, notes, photo_path)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
}

func TestListRelationships_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(`
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`).
		WithArgs("t1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	rec := httptest.NewRecorder()
	s.People.ListRelationships(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

func TestLinkSpouse_invalidJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.People.LinkSpouse(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(`{`), "treeID", "t1"))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestLinkHandlers_invalidJSON(t *testing.T) {
	cases := []struct {
		name    string
		handler func(*PeopleHandler, http.ResponseWriter, *http.Request)
	}{
		{"link sibling", (*PeopleHandler).LinkSibling},
		{"link mother child", (*PeopleHandler).LinkMotherChild},
		{"link father child", (*PeopleHandler).LinkFatherChild},
		{"unlink spouse", (*PeopleHandler).UnlinkSpouse},
		{"unlink sibling", (*PeopleHandler).UnlinkSibling},
		{"unlink parent child", (*PeopleHandler).UnlinkParentChild},
		{"unlink mother child", (*PeopleHandler).UnlinkMotherChild},
		{"unlink father child", (*PeopleHandler).UnlinkFatherChild},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _, _, done := newServerWithDB(t)
			defer done()
			rec := httptest.NewRecorder()
			tc.handler(s.People, rec, chiReq(t, http.MethodPost, "/", strings.NewReader(`{`), "treeID", "t1"))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("code %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListTrees_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qListFamilyTreesByUser).WithArgs("u1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "My", "c"),
	)
	rec := httptest.NewRecorder()
	ctx := withUserID(context.Background(), "u1")
	s.Trees.List(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

func TestCreateTree_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qInsertFamilyTreeAPI).WithArgs(sqlmock.AnyArg(), "u1", "Mano šeimos medis", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	rec := httptest.NewRecorder()
	ctx := withUserID(context.Background(), "u1")
	s.Trees.Create(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`)).WithContext(ctx))
	if rec.Code != http.StatusCreated {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestGetTree_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "N", "c"),
	)
	rec := httptest.NewRecorder()
	s.Trees.Get(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

func TestPatchTree_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qUpdateFamilyTreeName).WithArgs("X", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "X", "c"),
	)
	rec := httptest.NewRecorder()
	s.Trees.Patch(rec, chiReq(t, http.MethodPatch, "/", strings.NewReader(`{"name":"X"}`), "treeID", "t1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

func TestDeleteTree_handler_withMedia(t *testing.T) {
	root := t.TempDir()
	st := &media.Store{Root: root}
	s, mock, raw, done := newServerWithDB(t)
	defer done()
	s.Trees.Trees.Media = st
	mock.ExpectQuery(qListAttachmentPathsTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"stored_relative_path"}),
	)
	mock.ExpectExec(qDeleteFamilyTree).WithArgs("t1").WillReturnResult(sqlmock.NewResult(0, 1))
	rec := httptest.NewRecorder()
	s.Trees.Delete(rec, chiReq(t, http.MethodDelete, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
	_ = raw
}

func TestExportGedcom_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbListPeople()).WithArgs("t1").WillReturnRows(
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
	mock.ExpectQuery(dbListEventsByTreeJoin()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "person_id", "event_type", "date_text", "place", "notes", "created_at"}),
	)
	rec := httptest.NewRecorder()
	s.Gedcom.Export(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/plain") {
		body := rec.Body.String()
		if len(body) > 80 {
			body = body[:80]
		}
		t.Fatalf("%d ct=%s body=%s", rec.Code, rec.Header().Get("Content-Type"), body)
	}
}

func dbListEventsByTreeJoin() string {
	return `
SELECT e.id, e.person_id, e.event_type, e.date_text, e.place, e.notes, e.created_at
FROM events e
INNER JOIN people p ON p.id = e.person_id
WHERE p.tree_id = $1
ORDER BY e.person_id, LOWER(e.event_type), LOWER(e.date_text), e.created_at`
}

func dbListRelationships() string {
	return `
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`
}

func TestImportGedcom_handler_emptyIndividuals(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbListPeople()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}),
	)
	mock.ExpectQuery(dbListRelationships()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	ged := "0 HEAD\n1 CHAR UTF-8\n0 TRLR\n"
	rec := httptest.NewRecorder()
	s.Gedcom.Import(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(ged), "treeID", "t1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestImportGedcom_handler_nonemptyTree(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbListPeople()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	ged := "0 HEAD\n1 CHAR UTF-8\n0 TRLR\n"
	rec := httptest.NewRecorder()
	s.Gedcom.Import(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(ged), "treeID", "t1"))
	if rec.Code != http.StatusConflict {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), usermsg.GedcomTreeNotEmpty) {
		t.Fatalf("body: %s", rec.Body.String())
	}
}

func TestImportGedcom_emptyBody(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Gedcom.Import(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(""), "treeID", "t1"))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestMe_unauthorized(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Auth.Me(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestGetTree_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Trees.Get(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestPeopleContext_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	q := `
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`
	for i := 0; i < 6; i++ {
		mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(
			sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
		)
	}
	rec := httptest.NewRecorder()
	s.People.Context(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "p1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
	var body struct {
		Parents []interface{} `json:"parents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Parents) != 0 {
		t.Fatalf("err=%v body=%s", err, rec.Body.String())
	}
}
