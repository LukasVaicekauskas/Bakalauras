package db

import (
	"context"
	"database/sql"
)

type AttachmentRepository struct {
	db DBTX
}

func NewAttachmentRepository(db DBTX) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) WithTx(tx *sql.Tx) *AttachmentRepository {
	return &AttachmentRepository{db: tx}
}

const insertAttachment = `INSERT INTO attachments (id, person_id, original_name, stored_relative_path, mime_type, description, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`

func (r *AttachmentRepository) Insert(ctx context.Context, a Attachment) error {
	_, err := r.db.ExecContext(ctx, insertAttachment,
		a.ID, a.PersonID, a.OriginalName, a.StoredRelativePath, a.MimeType, a.Description, a.CreatedAt)
	return err
}

const listAttachmentsByPerson = `
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2
ORDER BY a.created_at DESC`

func (r *AttachmentRepository) ListByPerson(ctx context.Context, treeID, personID string) ([]Attachment, error) {
	rows, err := r.db.QueryContext(ctx, listAttachmentsByPerson, personID, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.PersonID, &a.OriginalName, &a.StoredRelativePath, &a.MimeType, &a.Description, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

const getAttachment = `
SELECT a.id, a.person_id, a.original_name, a.stored_relative_path, a.mime_type, a.description, a.created_at
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.id = $1 AND p.tree_id = $2
LIMIT 1`

func (r *AttachmentRepository) Get(ctx context.Context, treeID, id string) (Attachment, error) {
	row := r.db.QueryRowContext(ctx, getAttachment, id, treeID)
	var a Attachment
	err := row.Scan(&a.ID, &a.PersonID, &a.OriginalName, &a.StoredRelativePath, &a.MimeType, &a.Description, &a.CreatedAt)
	return a, err
}

const deleteAttachment = `
DELETE FROM attachments a
USING people p
WHERE a.id = $1 AND a.person_id = p.id AND p.tree_id = $2`

func (r *AttachmentRepository) Delete(ctx context.Context, treeID, id string) error {
	_, err := r.db.ExecContext(ctx, deleteAttachment, id, treeID)
	return err
}

const listAttachmentPathsForTree = `
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE p.tree_id = $1`

func (r *AttachmentRepository) ListAllPathsForTree(ctx context.Context, treeID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, listAttachmentPathsForTree, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

const listAttachmentPathsByPerson = `
SELECT a.stored_relative_path
FROM attachments a
INNER JOIN people p ON p.id = a.person_id
WHERE a.person_id = $1 AND p.tree_id = $2`

func (r *AttachmentRepository) ListPathsByPerson(ctx context.Context, treeID, personID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, listAttachmentPathsByPerson, personID, treeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
