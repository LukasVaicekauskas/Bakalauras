package db

import (
	"context"
	"database/sql"
)

type TreeRepository struct {
	db DBTX
}

func NewTreeRepository(db DBTX) *TreeRepository {
	return &TreeRepository{db: db}
}

func (r *TreeRepository) WithTx(tx *sql.Tx) *TreeRepository {
	return &TreeRepository{db: tx}
}

func (r *TreeRepository) Insert(ctx context.Context, t FamilyTree) error {
	const qry = `INSERT INTO family_trees (id, user_id, name, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, qry, t.ID, t.UserID, t.Name, t.CreatedAt)
	return err
}

func (r *TreeRepository) ListByUser(ctx context.Context, userID string) ([]FamilyTree, error) {
	const qry = `SELECT id, user_id, name, created_at FROM family_trees WHERE user_id = $1 ORDER BY created_at DESC, name`
	rows, err := r.db.QueryContext(ctx, qry, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FamilyTree
	for rows.Next() {
		var t FamilyTree
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *TreeRepository) Get(ctx context.Context, id string) (FamilyTree, error) {
	const qry = `SELECT id, user_id, name, created_at FROM family_trees WHERE id = $1 LIMIT 1`
	row := r.db.QueryRowContext(ctx, qry, id)
	var t FamilyTree
	err := row.Scan(&t.ID, &t.UserID, &t.Name, &t.CreatedAt)
	return t, err
}

func (r *TreeRepository) UpdateName(ctx context.Context, treeID, name string) error {
	const qry = `UPDATE family_trees SET name = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, qry, name, treeID)
	return err
}

func (r *TreeRepository) Delete(ctx context.Context, id string) error {
	const qry = `DELETE FROM family_trees WHERE id = $1`
	_, err := r.db.ExecContext(ctx, qry, id)
	return err
}
