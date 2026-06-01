package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"strings"
	"testing"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	qInsertAttachment = `INSERT INTO attachments (id, person_id, original_name, stored_relative_path, mime_type, description, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	qListAttachments  = `
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2
ORDER BY a.created_at DESC`
	qGetAttachment = `
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`
	qDeleteAttachment = `
DELETE FROM attachments a
USING people p
WHERE a.id = $1 AND a.person_id = p.id AND p.tree_id = $2`
	qListAttachPathsPerson = `
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2`
)

func attachmentRow(id, personID, name, path, mime, desc, created string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "person_id", "original_name", "stored_relative_path", "mime_type", "description", "created_at",
	}).AddRow(id, personID, name, path, mime, desc, created)
}

func newAttachmentService(t *testing.T) (*AttachmentService, sqlmock.Sqlmock, *media.Store, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	ms := &media.Store{Root: t.TempDir()}
	people := &PersonService{Repo: store.People}
	s := &AttachmentService{Repo: store.Attachments, People: people, Media: ms}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return s, mock, ms, done
}

// Minimal valid JPEG header for mime detection.
var tinyJPEG = []byte{
	0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01,
	0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0xff, 0xd9,
}

func TestAttachmentService_ListByPerson(t *testing.T) {
	s, mock, _, done := newAttachmentService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectQuery(qListAttachments).WithArgs("p1", "t1").WillReturnRows(
		attachmentRow("a1", "p1", "pic.jpg", "p1/x.jpg", "image/jpeg", "", "now"),
	)
	list, err := s.ListByPerson(context.Background(), "t1", "p1")
	if err != nil || len(list) != 1 {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestAttachmentService_Upload_noMedia(t *testing.T) {
	s, _, _, done := newAttachmentService(t)
	defer done()
	s.Media = nil
	_, err := s.Upload(context.Background(), "t1", "p1", UploadAttachmentInput{Payload: tinyJPEG})
	if err == nil || err.Error() != usermsg.MediaNotConfigured {
		t.Fatalf("%v", err)
	}
}

func TestAttachmentService_Upload_tooLarge(t *testing.T) {
	s, mock, _, done := newAttachmentService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	big := make([]byte, MaxAttachmentBytes+1)
	_, err := s.Upload(context.Background(), "t1", "p1", UploadAttachmentInput{Filename: "x.jpg", Payload: big})
	if err == nil || err.Error() != usermsg.FileTooLarge {
		t.Fatalf("%v", err)
	}
}

func TestAttachmentService_Upload_success(t *testing.T) {
	s, mock, _, done := newAttachmentService(t)
	defer done()
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", ""))
	mock.ExpectExec(qInsertAttachment).
		WithArgs(sqlmock.AnyArg(), "p1", "pic.jpg", sqlmock.AnyArg(), "image/jpeg", "desc", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	a, err := s.Upload(context.Background(), "t1", "p1", UploadAttachmentInput{
		Filename: "pic.jpg", ContentType: "image/jpeg", Payload: tinyJPEG, Description: "desc",
	})
	if err != nil || a.PersonID != "p1" || a.MimeType != "image/jpeg" {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestAttachmentService_Get_and_FilePath(t *testing.T) {
	s, mock, ms, done := newAttachmentService(t)
	defer done()
	mock.ExpectQuery(qGetAttachment).WithArgs("a1", "t1").
		WillReturnRows(attachmentRow("a1", "p1", "pic.jpg", "p1/x.jpg", "image/jpeg", "", "now"))
	a, err := s.Get(context.Background(), "t1", "a1")
	if err != nil || a.ID != "a1" {
		t.Fatalf("%+v %v", a, err)
	}
	abs, err := s.FilePath(a.StoredRelativePath)
	if err != nil || !strings.HasPrefix(abs, ms.Root) {
		t.Fatalf("%q %v", abs, err)
	}
}

func TestAttachmentService_Delete_clearsPhoto(t *testing.T) {
	s, mock, _, done := newAttachmentService(t)
	defer done()
	photoURL := "/api/trees/t1/attachments/a1/file"
	mock.ExpectQuery(qGetAttachment).WithArgs("a1", "t1").
		WillReturnRows(attachmentRow("a1", "p1", "pic.jpg", "p1/x.jpg", "image/jpeg", "", "now"))
	mock.ExpectQuery(qGetPerson).WithArgs("p1", "t1").
		WillReturnRows(personRow("p1", "A", "B", 0, sql.NullString{}, sql.NullString{}, "", photoURL))
	mock.ExpectExec(qUpdatePerson).
		WithArgs("A", "B", 0, nil, nil, "", "", "p1", "t1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(qDeleteAttachment).WithArgs("a1", "t1").WillReturnResult(sqlmock.NewResult(0, 1))

	path, err := s.Delete(context.Background(), "t1", "a1", photoURL)
	if err != nil || path != "p1/x.jpg" {
		t.Fatalf("%q %v", path, err)
	}
}

func TestReadLimited(t *testing.T) {
	data, err := ReadLimited(bytes.NewReader([]byte("hello")), 10)
	if err != nil || string(data) != "hello" {
		t.Fatalf("%q %v", data, err)
	}
	_, err = ReadLimited(bytes.NewReader(make([]byte, 5)), 3)
	if err == nil || err.Error() != usermsg.FileTooLarge {
		t.Fatalf("%v", err)
	}
	_, err = ReadLimited(io.NopCloser(errReader{}), 10)
	if err == nil {
		t.Fatal("read error")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read fail") }
