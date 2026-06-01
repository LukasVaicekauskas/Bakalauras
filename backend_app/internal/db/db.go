// Package db is SQL data access; schema in sql/schema.sql.
package db

import (
	"context"
	"database/sql"
)

// DBTX is the minimal database interface repositories use.
type DBTX interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}

// Repositories groups domain repositories sharing one connection or transaction.
type Repositories struct {
	Users         *UserRepository
	Sessions      *SessionRepository
	Trees         *TreeRepository
	People        *PersonRepository
	Relationships *RelationshipRepository
	Attachments   *AttachmentRepository
	Events        *EventRepository
}

// New builds repositories over db.
func New(db DBTX) *Repositories {

	return &Repositories{
		Users:         NewUserRepository(db),
		Sessions:      NewSessionRepository(db),
		Trees:         NewTreeRepository(db),
		People:        NewPersonRepository(db),
		Relationships: NewRelationshipRepository(db),
		Attachments:   NewAttachmentRepository(db),
		Events:        NewEventRepository(db),
	}
}

// WithTx returns repositories that use the transaction.
func (r *Repositories) WithTx(tx *sql.Tx) *Repositories {
	return New(tx)
}
