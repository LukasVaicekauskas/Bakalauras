package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"familytree/backend/internal/media"
	"familytree/backend/internal/service"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
)

const qInsertRelationshipAPI = `INSERT INTO relationships (id, source_person_id, target_person_id, type) VALUES ($1, $2, $3, $4)`

func personRows(id, given, fam string, gender int) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path",
	}).AddRow(id, given, fam, gender, nil, nil, "", "")
}

func expectLinkSpouseMocks(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(dbGetPerson()).WithArgs("a", "t1").WillReturnRows(personRows("a", "A", "", 0))
	mock.ExpectQuery(dbGetPerson()).WithArgs("b", "t1").WillReturnRows(personRows("b", "B", "", 0))
	mock.ExpectQuery(dbListRelationships()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	mock.ExpectQuery(dbListRelationships()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	mock.ExpectQuery(dbGetPerson()).WithArgs("a", "t1").WillReturnRows(personRows("a", "A", "", 0))
	mock.ExpectQuery(dbGetPerson()).WithArgs("b", "t1").WillReturnRows(personRows("b", "B", "", 0))
	mock.ExpectExec(qInsertRelationshipAPI).WithArgs(sqlmock.AnyArg(), "a", "b", service.RelSpouse).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationshipAPI).WithArgs(sqlmock.AnyArg(), "b", "a", service.RelSpouse).WillReturnResult(sqlmock.NewResult(0, 1))
}

func expectLinkSiblingMocks(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(dbGetPerson()).WithArgs("a", "t1").WillReturnRows(personRows("a", "A", "", 0))
	mock.ExpectQuery(dbGetPerson()).WithArgs("b", "t1").WillReturnRows(personRows("b", "B", "", 0))
	mock.ExpectQuery(dbListRelationships()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}),
	)
	mock.ExpectQuery(dbGetPerson()).WithArgs("a", "t1").WillReturnRows(personRows("a", "A", "", 0))
	mock.ExpectQuery(dbGetPerson()).WithArgs("b", "t1").WillReturnRows(personRows("b", "B", "", 0))
	mock.ExpectExec(qInsertRelationshipAPI).WithArgs(sqlmock.AnyArg(), "a", "b", service.RelSibling).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertRelationshipAPI).WithArgs(sqlmock.AnyArg(), "b", "a", service.RelSibling).WillReturnResult(sqlmock.NewResult(0, 1))
}

func expectUnlinkSpouseMocks(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(dbListRelationships()).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "a", "b", service.RelSpouse).
			AddRow("r2", "b", "a", service.RelSpouse),
	)
	mock.ExpectExec(`DELETE FROM relationships r
WHERE r.id = $1
  AND EXISTS (SELECT 1 FROM people p WHERE p.id = r.source_person_id AND p.tree_id = $2)
  AND EXISTS (SELECT 1 FROM people p2 WHERE p2.id = r.target_person_id AND p2.tree_id = $2)`).
		WithArgs("r1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM relationships r
WHERE r.id = $1
  AND EXISTS (SELECT 1 FROM people p WHERE p.id = r.source_person_id AND p.tree_id = $2)
  AND EXISTS (SELECT 1 FROM people p2 WHERE p2.id = r.target_person_id AND p2.tree_id = $2)`).
		WithArgs("r2", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestGetPerson_handler_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(personRows("p1", "Ann", "Lee", 1))
	rec := httptest.NewRecorder()
	s.People.Get(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "p1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestDeletePerson_handler_withMedia(t *testing.T) {
	root := t.TempDir()
	st := &media.Store{Root: root}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.People.Media = st
	mock.ExpectQuery(`
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2`).WithArgs("p1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{"stored_relative_path"}).AddRow("p1/f.jpg"))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM people WHERE id = $1 AND tree_id = $2`).WithArgs("p1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	rec := httptest.NewRecorder()
	s.People.Delete(rec, chiReq(t, http.MethodDelete, "/", nil, "treeID", "t1", "id", "p1"))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestPeopleContext_withParentsAndMother(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	q := dbListRelationships()
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "mom", "c", service.RelMotherChild),
	)
	mock.ExpectQuery(dbGetPerson()).WithArgs("mom", "t1").WillReturnRows(personRows("mom", "Mom", "X", service.GenderFemale))
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}).
			AddRow("r1", "mom", "c", service.RelMotherChild),
	)
	mock.ExpectQuery(dbGetPerson()).WithArgs("mom", "t1").WillReturnRows(personRows("mom", "Mom", "X", service.GenderFemale))
	mock.ExpectQuery(q).WithArgs("t1").WillReturnRows(sqlmock.NewRows([]string{"id", "source_person_id", "target_person_id", "type"}))

	rec := httptest.NewRecorder()
	s.People.Context(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "c"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
	var body struct {
		Mother *struct{ ID string `json:"id"` } `json:"mother"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Mother == nil || body.Mother.ID != "mom" {
		t.Fatalf("body=%s err=%v", rec.Body.String(), err)
	}
}

func TestLinkSpouse_handler_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	expectLinkSpouseMocks(mock)
	body := `{"person_id":"a","other_id":"b"}`
	rec := httptest.NewRecorder()
	s.People.LinkSpouse(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(body), "treeID", "t1"))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestLinkSibling_handler_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	expectLinkSiblingMocks(mock)
	body := `{"person_id":"a","other_id":"b"}`
	rec := httptest.NewRecorder()
	s.People.LinkSibling(rec, chiReq(t, http.MethodPost, "/", strings.NewReader(body), "treeID", "t1"))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestUnlinkSpouse_handler_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	expectUnlinkSpouseMocks(mock)
	body := `{"person_id":"a","other_id":"b"}`
	rec := httptest.NewRecorder()
	s.People.UnlinkSpouse(rec, chiReq(t, http.MethodDelete, "/", strings.NewReader(body), "treeID", "t1"))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestPatchPerson_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.People.Patch(rec, chiReq(t, http.MethodPatch, "/", strings.NewReader(`{"given_name":"X"}`), "treeID", "t1", "id", "p1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestListTrees_unauthorized(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Trees.List(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestCreateTree_invalidJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	ctx := withUserID(context.Background(), "u1")
	s.Trees.Create(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`)).WithContext(ctx))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestPatchTree_emptyName(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Trees.Patch(rec, chiReq(t, http.MethodPatch, "/", strings.NewReader(`{"name":"  "}`), "treeID", "t1"))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestPatchTree_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qUpdateFamilyTreeName).WithArgs("X", "t1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Trees.Patch(rec, chiReq(t, http.MethodPatch, "/", strings.NewReader(`{"name":"X"}`), "treeID", "t1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestRegister_invalidJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Auth.Register(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestLogin_invalidJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Auth.Login(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestRegister_sessionInsertFails(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qInsertUserAPI).WithArgs(sqlmock.AnyArg(), "newuser", sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qInsertSession).WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnError(sql.ErrConnDone)
	rec := httptest.NewRecorder()
	body := `{"login":"newuser","password":"password123","password_repeat":"password123"}`
	s.Auth.Register(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if rec.Code != http.StatusInternalServerError {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestMe_userNotFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetUserByID).WithArgs("u1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Auth.Me(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(withUserID(context.Background(), "u1")))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestRequireTreeOwner_missingTreeID(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	h := s.Auth.RequireTreeOwner(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(withUserID(context.Background(), "u1")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestRequireTreeOwner_unauthorized(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	h := s.Auth.RequireTreeOwner(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestRequireTreeOwner_success(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTree).WithArgs("t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "T", "c"),
	)
	var sawUID bool
	h := s.Auth.RequireTreeOwner(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		uid, ok := userIDFrom(r.Context())
		sawUID = ok && uid == "u1"
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqWithUserAndTreeID(t, "u1", "t1"))
	if rec.Code != http.StatusOK || !sawUID {
		t.Fatalf("code=%d sawUID=%v", rec.Code, sawUID)
	}
}

func TestRequireAuth_sessionExpiredMessage(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(qGetSession).WithArgs("tok").WillReturnError(sql.ErrConnDone)
	h := s.Auth.RequireAuth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "tok"})
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatal(rec.Code)
	}
}

func TestCreateEvent_invalidJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Events.Create(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`)).WithContext(reqEvents(t, "t1", "id", "p1").Context()))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestCreateEvent_personNotFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	body := `{"event_type":"BIRT"}`
	s.Events.Create(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(reqEvents(t, "t1", "id", "p1").Context()))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestGetEvent_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Events.Get(rec, reqEvents(t, "t1", "id", "e1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestDeleteEvent_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetEventJoin()).WithArgs("e1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Events.Delete(rec, reqEvents(t, "t1", "id", "e1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestListEvents_personNotFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Events.ListByPerson(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestImportGedcom_readBodyError(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	req := chiReq(t, http.MethodPost, "/", errReadCloser{}, "treeID", "t1")
	s.Gedcom.Import(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}

func TestImportGedcom_successEmptyTree(t *testing.T) {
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
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestUploadAttachment_missingFileField(t *testing.T) {
	st := &media.Store{Root: t.TempDir()}
	s, _, _, done := newServerWithDB(t)
	defer done()
	s.Attachments.Attachments.Media = st

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("description", "x")
	_ = w.Close()

	rec := httptest.NewRecorder()
	req := chiReq(t, http.MethodPost, "/", body, "treeID", "t1", "id", "p1")
	req.Header.Set("Content-Type", w.FormDataContentType())
	s.Attachments.Upload(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), usermsg.MissingFileField) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestUploadAttachment_unsupportedType(t *testing.T) {
	st := &media.Store{Root: t.TempDir()}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.Attachments.Attachments.Media = st
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(personRows("p1", "A", "B", 0))

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, _ := w.CreateFormFile("file", "evil.exe")
	_, _ = part.Write([]byte{0x4d, 0x5a, 0x90, 0x00})
	_ = w.Close()

	rec := httptest.NewRecorder()
	req := chiReq(t, http.MethodPost, "/", body, "treeID", "t1", "id", "p1")
	req.Header.Set("Content-Type", w.FormDataContentType())
	s.Attachments.Upload(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestServeAttachment_mediaNotConfigured(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`).WithArgs("a1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at",
		}).AddRow("a1", "p1", "f.jpg", "p1/f.jpg", "image/jpeg", "", "now"))
	rec := httptest.NewRecorder()
	s.Attachments.ServeFile(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "a1"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal(rec.Code)
	}
}

func TestDeleteTree_dbError(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectExec(qDeleteFamilyTree).WithArgs("t1").WillReturnError(sql.ErrConnDone)
	rec := httptest.NewRecorder()
	s.Trees.Delete(rec, chiReq(t, http.MethodDelete, "/", nil, "treeID", "t1"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatal(rec.Code)
	}
}

func TestDeleteAttachment_notFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`).WithArgs("a1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Attachments.Delete(rec, chiReq(t, http.MethodDelete, "/", nil, "treeID", "t1", "id", "a1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

type errReadCloser struct{}

func (errReadCloser) Read([]byte) (int, error) { return 0, sql.ErrConnDone }
func (errReadCloser) Close() error             { return nil }
