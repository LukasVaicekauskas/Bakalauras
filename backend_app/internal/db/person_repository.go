package db

import (
	"context"
	"database/sql"
)

type PersonRepository struct {
	db DBTX
}

func NewPersonRepository(db DBTX) *PersonRepository {
	return &PersonRepository{db: db}
}

func (r *PersonRepository) WithTx(tx *sql.Tx) *PersonRepository {
	return &PersonRepository{db: tx}
}

const listPeople = `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE tree_id = $1
ORDER BY family_name, given_name`

func (r *PersonRepository) List(ctx context.Context, treeID string) ([]Person, error) {
	rows, err := r.db.QueryContext(ctx, listPeople, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(
			&p.ID, &p.GivenName, &p.FamilyName, &p.Gender,
			&p.BirthDate, &p.DeathDate, &p.Notes, &p.PhotoPath,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

const getPerson = `
SELECT id, given_name, family_name, gender, birth_date, death_date, notes, photo_path
FROM people
WHERE id = $1 AND tree_id = $2 LIMIT 1`

func (r *PersonRepository) Get(ctx context.Context, treeID, id string) (Person, error) {
	row := r.db.QueryRowContext(ctx, getPerson, id, treeID)
	var p Person
	err := row.Scan(
		&p.ID, &p.GivenName, &p.FamilyName, &p.Gender,
		&p.BirthDate, &p.DeathDate, &p.Notes, &p.PhotoPath,
	)
	return p, err
}

const createPerson = `
INSERT INTO people (tree_id, id, given_name, family_name, gender, birth_date, death_date, notes, photo_path)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

func (r *PersonRepository) Create(ctx context.Context, treeID string, p Person) error {
	bd, dd := nullStringValue(p.BirthDate), nullStringValue(p.DeathDate)
	_, err := r.db.ExecContext(ctx, createPerson,
		treeID, p.ID, p.GivenName, p.FamilyName, p.Gender, bd, dd, p.Notes, p.PhotoPath)
	return err
}

const updatePerson = `
UPDATE people
SET given_name = $1, family_name = $2, gender = $3, birth_date = $4, death_date = $5, notes = $6, photo_path = $7
WHERE id = $8 AND tree_id = $9`

func (r *PersonRepository) Update(ctx context.Context, treeID string, p Person) error {
	bd, dd := nullStringValue(p.BirthDate), nullStringValue(p.DeathDate)
	_, err := r.db.ExecContext(ctx, updatePerson,
		p.GivenName, p.FamilyName, p.Gender, bd, dd, p.Notes, p.PhotoPath, p.ID, treeID)
	return err
}

const deletePerson = `DELETE FROM people WHERE id = $1 AND tree_id = $2`

func (r *PersonRepository) Delete(ctx context.Context, treeID, id string) error {
	_, err := r.db.ExecContext(ctx, deletePerson, id, treeID)
	return err
}
