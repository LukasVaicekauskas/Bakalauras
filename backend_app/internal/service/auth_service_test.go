package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/usermsg"

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"
)

const (
	qInsertUserAuth       = `INSERT INTO users (id, username, password_hash, created_at) VALUES ($1, $2, $3, $4)`
	qGetUserByUsername    = `SELECT id, username, password_hash, created_at FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`
	qGetUserByIDAuth      = `SELECT id, username, password_hash, created_at FROM users WHERE id = $1 LIMIT 1`
	qInsertSessionAuth    = `INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`
	qGetSessionAuth       = `SELECT user_id, expires_at FROM sessions WHERE token = $1 LIMIT 1`
	qDeleteSessionAuth    = `DELETE FROM sessions WHERE token = $1`
	qGetFamilyTreeAuth    = `SELECT id, user_id, name, created_at FROM family_trees WHERE id = $1 LIMIT 1`
)

func userRow(id, username, hash, created string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at"}).
		AddRow(id, username, hash, created)
}

func newAuthService(t *testing.T) (*AuthService, sqlmock.Sqlmock, func()) {
	t.Helper()
	raw, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	store := db.New(raw)
	s := &AuthService{Users: store.Users, Sessions: store.Sessions, Trees: store.Trees}
	done := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		_ = raw.Close()
	}
	return s, mock, done
}

func TestAuthService_Register_validation(t *testing.T) {
	s, _, done := newAuthService(t)
	defer done()

	_, err := s.Register(context.Background(), RegisterInput{Login: "ab", Password: "12345678", PasswordRepeat: "12345678"})
	if err == nil || err.Error() != usermsg.InvalidUsername {
		t.Fatalf("username: %v", err)
	}
	_, err = s.Register(context.Background(), RegisterInput{Login: "validuser", Password: "short", PasswordRepeat: "short"})
	if err == nil || err.Error() != usermsg.PasswordTooShort {
		t.Fatalf("password: %v", err)
	}
	_, err = s.Register(context.Background(), RegisterInput{Login: "validuser", Password: "12345678", PasswordRepeat: "other"})
	if err == nil || err.Error() != usermsg.PasswordsMismatch {
		t.Fatalf("repeat: %v", err)
	}
}

func TestAuthService_Register_success(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectExec(qInsertUserAuth).
		WithArgs(sqlmock.AnyArg(), "alice", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	p, err := s.Register(context.Background(), RegisterInput{
		Login: "alice", Password: "password1", PasswordRepeat: "password1",
	})
	if err != nil || p.Username != "alice" || p.ID == "" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestAuthService_Register_duplicate(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectExec(qInsertUserAuth).
		WithArgs(sqlmock.AnyArg(), "alice", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(errors.New("duplicate key value"))

	_, err := s.Register(context.Background(), RegisterInput{
		Login: "alice", Password: "password1", PasswordRepeat: "password1",
	})
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("%v", err)
	}
}

func TestAuthService_Login_success(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret12"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(qGetUserByUsername).WithArgs("bob").
		WillReturnRows(userRow("uid1", "bob", string(hash), "now"))

	p, err := s.Login(context.Background(), "bob", "secret12")
	if err != nil || p.ID != "uid1" || p.Username != "bob" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestAuthService_Login_badPassword(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret12"), bcrypt.MinCost)
	mock.ExpectQuery(qGetUserByUsername).WithArgs("bob").
		WillReturnRows(userRow("uid1", "bob", string(hash), "now"))

	_, err := s.Login(context.Background(), "bob", "wrong")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("%v", err)
	}
}

func TestAuthService_Logout_emptyToken(t *testing.T) {
	s, _, done := newAuthService(t)
	defer done()
	if err := s.Logout(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
}

func TestAuthService_Logout_deletesSession(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectExec(qDeleteSessionAuth).WithArgs("tok").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := s.Logout(context.Background(), "tok"); err != nil {
		t.Fatal(err)
	}
}

func TestAuthService_GetUser(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectQuery(qGetUserByIDAuth).WithArgs("uid1").
		WillReturnRows(userRow("uid1", "bob", "hash", "now"))
	p, err := s.GetUser(context.Background(), "uid1")
	if err != nil || p.Username != "bob" {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestAuthService_NewSession(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectExec(qInsertSessionAuth).
		WithArgs(sqlmock.AnyArg(), "uid1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	tok, exp, err := s.NewSession(context.Background(), "uid1")
	if err != nil || tok == "" || exp.Before(time.Now()) {
		t.Fatalf("tok=%q exp=%v err=%v", tok, exp, err)
	}
}

func TestAuthService_ValidateSession_success(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	exp := time.Now().Add(time.Hour)
	mock.ExpectQuery(qGetSessionAuth).WithArgs("tok").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "expires_at"}).AddRow("uid1", exp))
	uid, err := s.ValidateSession(context.Background(), "tok")
	if err != nil || uid != "uid1" {
		t.Fatalf("%q %v", uid, err)
	}
}

func TestAuthService_ValidateSession_expired(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	exp := time.Now().Add(-time.Hour)
	mock.ExpectQuery(qGetSessionAuth).WithArgs("tok").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "expires_at"}).AddRow("uid1", exp))
	mock.ExpectExec(qDeleteSessionAuth).WithArgs("tok").WillReturnResult(sqlmock.NewResult(0, 1))
	_, err := s.ValidateSession(context.Background(), "tok")
	if err == nil || err.Error() != usermsg.SessionExpired {
		t.Fatalf("%v", err)
	}
}

func TestAuthService_EnsureTreeOwner(t *testing.T) {
	s, mock, done := newAuthService(t)
	defer done()
	mock.ExpectQuery(qGetFamilyTreeAuth).WithArgs("t1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u1", "N", "c"))
	if err := s.EnsureTreeOwner(context.Background(), "u1", "t1"); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(qGetFamilyTreeAuth).WithArgs("t1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "name", "created_at"}).AddRow("t1", "u2", "N", "c"))
	if !errors.Is(s.EnsureTreeOwner(context.Background(), "u1", "t1"), ErrForbidden) {
		t.Fatal("forbidden")
	}

	mock.ExpectQuery(qGetFamilyTreeAuth).WithArgs("missing").WillReturnError(sql.ErrNoRows)
	if !errors.Is(s.EnsureTreeOwner(context.Background(), "u1", "missing"), ErrNotFound) {
		t.Fatal("not found")
	}
}
