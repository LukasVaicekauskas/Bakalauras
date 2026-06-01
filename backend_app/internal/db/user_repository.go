package db

import (
	"context"
	"database/sql"
)

type UserRepository struct {
	db DBTX
}

func NewUserRepository(db DBTX) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) WithTx(tx *sql.Tx) *UserRepository {
	return &UserRepository{db: tx}
}

func (r *UserRepository) Insert(ctx context.Context, u User) error {
	const qry = `INSERT INTO users (id, username, password_hash, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, qry, u.ID, u.Username, u.PasswordHash, u.CreatedAt)
	return err
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	const qry = `SELECT id, username, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`
	row := r.db.QueryRowContext(ctx, qry, username)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (User, error) {
	const qry = `SELECT id, username, password_hash, created_at FROM users WHERE id = $1 LIMIT 1`
	row := r.db.QueryRowContext(ctx, qry, id)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, err
}
