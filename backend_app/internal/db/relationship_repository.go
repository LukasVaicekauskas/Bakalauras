package db

import (
	"context"
	"database/sql"
)

type RelationshipRepository struct {
	db DBTX
}

func NewRelationshipRepository(db DBTX) *RelationshipRepository {
	return &RelationshipRepository{db: db}
}

func (r *RelationshipRepository) WithTx(tx *sql.Tx) *RelationshipRepository {
	return &RelationshipRepository{db: tx}
}

const listRelationships = `
SELECT r.id, r.source_person_id, r.target_person_id, r.type
FROM relationships r
INNER JOIN people ps ON ps.id = r.source_person_id
INNER JOIN people pt ON pt.id = r.target_person_id
WHERE ps.tree_id = $1 AND pt.tree_id = $1`

func (r *RelationshipRepository) List(ctx context.Context, treeID string) ([]Relationship, error) {
	rows, err := r.db.QueryContext(ctx, listRelationships, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Relationship
	for rows.Next() {
		var rel Relationship
		if err := rows.Scan(&rel.ID, &rel.SourcePersonID, &rel.TargetPersonID, &rel.Type); err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []Relationship{}, nil
	}
	return out, nil
}

const deleteRelationship = `
DELETE FROM relationships r
WHERE r.id = $1
  AND EXISTS (SELECT 1 FROM people p WHERE p.id = r.source_person_id AND p.tree_id = $2)
  AND EXISTS (SELECT 1 FROM people p2 WHERE p2.id = r.target_person_id AND p2.tree_id = $2)`

func (r *RelationshipRepository) Delete(ctx context.Context, treeID, id string) error {
	_, err := r.db.ExecContext(ctx, deleteRelationship, id, treeID)
	return err
}

const insertRelationship = `INSERT INTO relationships (id, source_person_id, target_person_id, type) VALUES ($1, $2, $3, $4)`

func (r *RelationshipRepository) Insert(ctx context.Context, rel Relationship) error {
	_, err := r.db.ExecContext(ctx, insertRelationship, rel.ID, rel.SourcePersonID, rel.TargetPersonID, rel.Type)
	return err
}
