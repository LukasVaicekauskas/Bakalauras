package service

import (
	"errors"
	"strings"

	"familytree/backend/internal/usermsg"
)

var (
	ErrNotFound        = errors.New(usermsg.NotFound)
	ErrUsernameTaken   = errors.New(usermsg.UsernameTaken)
	ErrDuplicatePerson = errors.New(usermsg.DuplicatePerson)
	ErrTreeNotEmpty    = errors.New(usermsg.GedcomTreeNotEmpty)
	ErrForbidden       = errors.New(usermsg.Forbidden)
	ErrInvalidCredentials = errors.New(usermsg.InvalidCredentials)
)

func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(strings.ToLower(msg), "unique")
}
