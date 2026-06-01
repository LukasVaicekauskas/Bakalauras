package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
)

const MaxAttachmentBytes = 32 << 20

type AttachmentService struct {
	Repo   *db.AttachmentRepository
	People *PersonService
	Media  *media.Store
}

type UploadAttachmentInput struct {
	Filename    string
	ContentType string
	Payload     []byte
	Description string
}

func (s *AttachmentService) ListByPerson(ctx context.Context, treeID, personID string) ([]db.Attachment, error) {
	if _, err := s.People.Get(ctx, treeID, personID); err != nil {
		return nil, err
	}
	return s.Repo.ListByPerson(ctx, treeID, personID)
}

func (s *AttachmentService) Upload(ctx context.Context, treeID, personID string, in UploadAttachmentInput) (db.Attachment, error) {
	if s.Media == nil {
		return db.Attachment{}, errors.New(usermsg.MediaNotConfigured)
	}
	if _, err := s.People.Get(ctx, treeID, personID); err != nil {
		return db.Attachment{}, err
	}
	if len(in.Payload) > MaxAttachmentBytes {
		return db.Attachment{}, errors.New(usermsg.FileTooLarge)
	}

	mimeType := strings.TrimSpace(in.ContentType)
	if mimeType == "" || mimeType == "application/octet-stream" {
		if ext := filepath.Ext(in.Filename); ext != "" {
			if byExt := mime.TypeByExtension(ext); byExt != "" {
				mimeType = byExt
			}
		}
	}
	head := in.Payload
	if len(head) > 512 {
		head = head[:512]
	}
	if det := http.DetectContentType(head); det != "application/octet-stream" {
		if mimeType == "" || mimeType == "application/octet-stream" {
			mimeType = det
		}
	}
	if !media.AllowedMime(mimeType) {
		return db.Attachment{}, errors.New(usermsg.UnsupportedFileType)
	}

	relPath, _, err := s.Media.Save(personID, in.Filename, bytes.NewReader(in.Payload))
	if err != nil {
		return db.Attachment{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	a := db.Attachment{
		ID:                 uuid.New().String(),
		PersonID:           personID,
		OriginalName:       in.Filename,
		StoredRelativePath: relPath,
		MimeType:           mimeType,
		Description:        strings.TrimSpace(in.Description),
		CreatedAt:          now,
	}
	if err := s.Repo.Insert(ctx, a); err != nil {
		_ = s.Media.Remove(relPath)
		return db.Attachment{}, err
	}
	return a, nil
}

func (s *AttachmentService) Get(ctx context.Context, treeID, id string) (db.Attachment, error) {
	a, err := s.Repo.Get(ctx, treeID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Attachment{}, ErrNotFound
	}
	return a, err
}

func (s *AttachmentService) FilePath(storedRelativePath string) (string, error) {
	if s.Media == nil {
		return "", errors.New(usermsg.MediaNotConfigured)
	}
	return s.Media.FilePath(storedRelativePath)
}

func (s *AttachmentService) Delete(ctx context.Context, treeID, id, photoURL string) (storedPath string, err error) {
	a, err := s.Get(ctx, treeID, id)
	if err != nil {
		return "", err
	}
	p, err := s.People.Get(ctx, treeID, a.PersonID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(p.PhotoPath) == photoURL {
		p.PhotoPath = ""
		if err := s.People.Update(ctx, treeID, p); err != nil {
			return "", err
		}
	}
	if err := s.Repo.Delete(ctx, treeID, id); err != nil {
		return "", err
	}
	return a.StoredRelativePath, nil
}

func ReadLimited(r io.Reader, max int) ([]byte, error) {
	payload, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(payload) > max {
		return nil, errors.New(usermsg.FileTooLarge)
	}
	return payload, nil
}
