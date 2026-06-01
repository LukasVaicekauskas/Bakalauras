package api

import (
	"bytes"
	"database/sql"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"familytree/backend/internal/media"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListAttachments_handler(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2
ORDER BY a.created_at DESC`).
		WithArgs("p1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at"}))
	rec := httptest.NewRecorder()
	s.Attachments.List(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestUploadAttachment_noMedia(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.Attachments.Upload(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal(rec.Code)
	}
}

func TestListAttachments_personNotFound(t *testing.T) {
	s, mock, _, done := newServerWithDB(t)
	defer done()
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnError(sql.ErrNoRows)
	rec := httptest.NewRecorder()
	s.Attachments.List(rec, reqEvents(t, "t1", "id", "p1"))
	if rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestUploadAttachment_success(t *testing.T) {
	root := t.TempDir()
	st := &media.Store{Root: root}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.Media = st
	s.Attachments.Attachments.Media = st

	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", ""),
	)
	mock.ExpectExec(`INSERT INTO attachments (id, person_id, original_name, stored_relative_path, mime_type, description, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`).
		WithArgs(sqlmock.AnyArg(), "p1", "pic.jpg", sqlmock.AnyArg(), "image/jpeg", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, err := w.CreateFormFile("file", "pic.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(serviceTinyJPEG); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	rec := httptest.NewRecorder()
	req := chiReq(t, http.MethodPost, "/", body, "treeID", "t1", "id", "p1")
	req.Header.Set("Content-Type", w.FormDataContentType())
	s.Attachments.Upload(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestServeAttachment_file(t *testing.T) {
	root := t.TempDir()
	st := &media.Store{Root: root}
	rel, _, err := st.Save("p1", "pic.jpg", bytes.NewReader(serviceTinyJPEG))
	if err != nil {
		t.Fatal(err)
	}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.Media = st
	s.Attachments.Attachments.Media = st

	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`).WithArgs("a1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at",
		}).AddRow("a1", "p1", "pic.jpg", rel, "image/jpeg", "", "now"))

	rec := httptest.NewRecorder()
	s.Attachments.ServeFile(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "a1"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "image/jpeg") {
		t.Fatalf("%d ct=%s", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestDeleteAttachment_handler(t *testing.T) {
	root := t.TempDir()
	st := &media.Store{Root: root}
	rel, _, err := st.Save("p1", "pic.jpg", bytes.NewReader(serviceTinyJPEG))
	if err != nil {
		t.Fatal(err)
	}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.Media = st
	s.Attachments.Attachments.Media = st

	photoURL := attachmentFileURL("t1", "a1")
	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`).WithArgs("a1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at",
		}).AddRow("a1", "p1", "pic.jpg", rel, "image/jpeg", "", "now"))
	mock.ExpectQuery(dbGetPerson()).WithArgs("p1", "t1").WillReturnRows(
		sqlmock.NewRows([]string{"id", "given_name", "family_name", "gender", "birth_date", "death_date", "notes", "photo_path"}).
			AddRow("p1", "A", "B", 0, nil, nil, "", photoURL),
	)
	mock.ExpectExec(`
UPDATE people
SET given_name = $1, family_name = $2, gender = $3, birth_date = $4, death_date = $5, notes = $6, photo_path = $7
WHERE id = $8 AND tree_id = $9`).
		WithArgs("A", "B", 0, nil, nil, "", "", "p1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`
DELETE FROM attachments a
USING people p
WHERE a.id = $1 AND a.person_id = p.id AND p.tree_id = $2`).
		WithArgs("a1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))

	rec := httptest.NewRecorder()
	s.Attachments.Delete(rec, chiReq(t, http.MethodDelete, "/", nil, "treeID", "t1", "id", "a1"))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(st.Root); err != nil {
		t.Fatal(err)
	}
}

func TestServeAttachment_notFoundOnDisk(t *testing.T) {
	st := &media.Store{Root: t.TempDir()}
	s, mock, _, done := newServerWithDB(t)
	defer done()
	s.Attachments.Attachments.Media = st
	mock.ExpectQuery(`
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`).WithArgs("a1", "t1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at",
		}).AddRow("a1", "p1", "pic.jpg", "missing/file.jpg", "image/jpeg", "", "now"))

	rec := httptest.NewRecorder()
	s.Attachments.ServeFile(rec, chiReq(t, http.MethodGet, "/", nil, "treeID", "t1", "id", "a1"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("%d", rec.Code)
	}
}

var serviceTinyJPEG = []byte{
	0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01,
	0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0xff, 0xd9,
}

func TestUnlinkSpouse_handler_badJSON(t *testing.T) {
	s, _, _, done := newServerWithDB(t)
	defer done()
	rec := httptest.NewRecorder()
	s.People.UnlinkSpouse(rec, httptest.NewRequest(http.MethodDelete, "/", strings.NewReader(`{`)).WithContext(reqEvents(t, "t1").Context()))
	if rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
}
