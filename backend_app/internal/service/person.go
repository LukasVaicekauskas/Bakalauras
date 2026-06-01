package service

import (
	"context"
	"database/sql"
	"errors"

	"familytree/backend/internal/db"

	"github.com/google/uuid"
)

// PersonService owns person records in a family tree.
type PersonService struct {
	Repo        *db.PersonRepository
	Attachments *db.AttachmentRepository
	DB          *sql.DB // when set, Delete runs in a transaction for consistency
}

type CreatePersonInput struct {
	ID         *string `json:"id"`
	GivenName  string  `json:"given_name"`
	FamilyName string  `json:"family_name"`
	Gender     int     `json:"gender"`
	BirthDate  *string `json:"birth_date"`
	DeathDate  *string `json:"death_date"`
	Notes      string  `json:"notes"`
	PhotoPath  string  `json:"photo_path"`
}

type PersonPatch struct {
	GivenName  *string
	FamilyName *string
	Gender     *int
	BirthDate  *string
	DeathDate  *string
	Notes      *string
	PhotoPath  *string
}

func (s *PersonService) List(ctx context.Context, treeID string) ([]db.Person, error) {
	return s.Repo.List(ctx, treeID)
}

func (s *PersonService) Get(ctx context.Context, treeID, id string) (db.Person, error) {
	p, err := s.Repo.Get(ctx, treeID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Person{}, ErrNotFound
	}
	return p, err
}

func (s *PersonService) Create(ctx context.Context, treeID string, in CreatePersonInput) (db.Person, error) {
	id := ""
	if in.ID != nil && *in.ID != "" {
		id = *in.ID
	} else {
		id = uuid.New().String()
	}
	p := db.Person{
		ID: id, GivenName: in.GivenName, FamilyName: in.FamilyName,
		Gender: in.Gender, Notes: in.Notes, PhotoPath: in.PhotoPath,
	}
	p.BirthDate = optionalNullDate(in.BirthDate)
	p.DeathDate = optionalNullDate(in.DeathDate)
	if err := s.insert(ctx, treeID, p); err != nil {
		return db.Person{}, err
	}
	return s.Get(ctx, treeID, id)
}

// Insert stores a fully built person (used by GEDCOM import and other bulk loaders).
func (s *PersonService) Insert(ctx context.Context, treeID string, p db.Person) error {
	return s.insert(ctx, treeID, p)
}

func (s *PersonService) insert(ctx context.Context, treeID string, p db.Person) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	if err := s.Repo.Create(ctx, treeID, p); err != nil {
		if isDuplicateKey(err) {
			return ErrDuplicatePerson
		}
		return err
	}
	return nil
}

func (s *PersonService) Patch(ctx context.Context, treeID, id string, patch PersonPatch) (db.Person, error) {
	cur, err := s.Get(ctx, treeID, id)
	if err != nil {
		return db.Person{}, err
	}
	if patch.GivenName != nil {
		cur.GivenName = *patch.GivenName
	}
	if patch.FamilyName != nil {
		cur.FamilyName = *patch.FamilyName
	}
	if patch.Gender != nil {
		cur.Gender = *patch.Gender
	}
	if patch.BirthDate != nil {
		cur.BirthDate = optionalNullDate(patch.BirthDate)
	}
	if patch.DeathDate != nil {
		cur.DeathDate = optionalNullDate(patch.DeathDate)
	}
	if patch.Notes != nil {
		cur.Notes = *patch.Notes
	}
	if patch.PhotoPath != nil {
		cur.PhotoPath = *patch.PhotoPath
	}
	if err := s.update(ctx, treeID, cur); err != nil {
		return db.Person{}, err
	}
	return s.Get(ctx, treeID, id)
}

func (s *PersonService) Update(ctx context.Context, treeID string, p db.Person) error {
	return s.update(ctx, treeID, p)
}

func (s *PersonService) update(ctx context.Context, treeID string, p db.Person) error {
	if err := s.Repo.Update(ctx, treeID, p); err != nil {
		if isDuplicateKey(err) {
			return ErrDuplicatePerson
		}
		return err
	}
	return nil
}

func (s *PersonService) Delete(ctx context.Context, treeID, id string) error {
	if s.DB != nil {
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		repo := s.Repo.WithTx(tx)
		if err := repo.Delete(ctx, treeID, id); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	}
	return s.Repo.Delete(ctx, treeID, id)
}

func (s *PersonService) AttachmentPaths(ctx context.Context, treeID, personID string) ([]string, error) {
	return s.Attachments.ListPathsByPerson(ctx, treeID, personID)
}

func optionalNullDate(s *string) sql.NullString {
	if s == nil || *s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}
