package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/media"
	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
)

type TreeService struct {
	Trees       *db.TreeRepository
	Attachments *db.AttachmentRepository
	Media       *media.Store
}

type TreeSummary struct {
	ID        string
	Name      string
	CreatedAt string
}

func (s *TreeService) ListByUser(ctx context.Context, userID string) ([]TreeSummary, error) {
	list, err := s.Trees.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]TreeSummary, 0, len(list))
	for _, t := range list {
		out = append(out, TreeSummary{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt})
	}
	return out, nil
}

func (s *TreeService) Create(ctx context.Context, userID, name string) (TreeSummary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = usermsg.DefaultTreeName
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	t := db.FamilyTree{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      name,
		CreatedAt: now,
	}
	if err := s.Trees.Insert(ctx, t); err != nil {
		return TreeSummary{}, err
	}
	return TreeSummary{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt}, nil
}

func (s *TreeService) Get(ctx context.Context, treeID string) (TreeSummary, error) {
	t, err := s.Trees.Get(ctx, treeID)
	if err != nil {
		return TreeSummary{}, mapTreeErr(err)
	}
	return TreeSummary{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt}, nil
}

func (s *TreeService) Rename(ctx context.Context, treeID, name string) (TreeSummary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TreeSummary{}, errors.New(usermsg.NameRequired)
	}
	if err := s.Trees.UpdateName(ctx, treeID, name); err != nil {
		return TreeSummary{}, err
	}
	return s.Get(ctx, treeID)
}

func (s *TreeService) Delete(ctx context.Context, treeID string) ([]string, error) {
	var paths []string
	if s.Media != nil {
		var err error
		paths, err = s.Attachments.ListAllPathsForTree(ctx, treeID)
		if err != nil {
			return nil, err
		}
	}
	if err := s.Trees.Delete(ctx, treeID); err != nil {
		return nil, err
	}
	return paths, nil
}

func mapTreeErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
