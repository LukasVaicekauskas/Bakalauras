package db

import (
	"context"
	"database/sql"
	"time"
)

type SessionRepository struct {
	db DBTX
}

func NewSessionRepository(db DBTX) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) WithTx(tx *sql.Tx) *SessionRepository {
	return &SessionRepository{db: tx}
}

func (r *SessionRepository) Insert(ctx context.Context, token, userID string, expiresAt time.Time) error {
	const qry = `INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, qry, token, userID, expiresAt)
	return err
}

func (r *SessionRepository) Get(ctx context.Context, token string) (userID string, expiresAt time.Time, err error) {
	const qry = `SELECT user_id, expires_at FROM sessions WHERE token = $1 LIMIT 1`
	row := r.db.QueryRowContext(ctx, qry, token)
	err = row.Scan(&userID, &expiresAt)
	return userID, expiresAt, err
}

func (r *SessionRepository) Delete(ctx context.Context, token string) error {
	const qry = `DELETE FROM sessions WHERE token = $1`
	_, err := r.db.ExecContext(ctx, qry, token)
	return err
}
