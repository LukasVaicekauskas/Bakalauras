package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"familytree/backend/internal/db"
	"familytree/backend/internal/usermsg"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const SessionDuration = 7 * 24 * time.Hour

type AuthService struct {
	Users    *db.UserRepository
	Sessions *db.SessionRepository
	Trees    *db.TreeRepository
}

type UserProfile struct {
	ID       string
	Username string
}

type RegisterInput struct {
	Login          string
	Password       string
	PasswordRepeat string
}

func ValidUsername(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 3 || len(s) > 32 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '_' || r == '-':
		default:
			return false
		}
	}
	return true
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (UserProfile, error) {
	login := strings.TrimSpace(in.Login)
	if !ValidUsername(login) {
		return UserProfile{}, errors.New(usermsg.InvalidUsername)
	}
	if len(in.Password) < 8 {
		return UserProfile{}, errors.New(usermsg.PasswordTooShort)
	}
	if in.PasswordRepeat != in.Password {
		return UserProfile{}, errors.New(usermsg.PasswordsMismatch)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return UserProfile{}, err
	}
	uid := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	u := db.User{ID: uid, Username: login, PasswordHash: string(hash), CreatedAt: now}
	if err := s.Users.Insert(ctx, u); err != nil {
		if isDuplicateKey(err) {
			return UserProfile{}, ErrUsernameTaken
		}
		return UserProfile{}, err
	}
	return UserProfile{ID: uid, Username: login}, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (UserProfile, error) {
	login = strings.TrimSpace(login)
	u, err := s.Users.GetByUsername(ctx, login)
	if err != nil {
		return UserProfile{}, ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return UserProfile{}, ErrInvalidCredentials
	}
	return UserProfile{ID: u.ID, Username: u.Username}, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.Sessions.Delete(ctx, token)
}

func (s *AuthService) GetUser(ctx context.Context, userID string) (UserProfile, error) {
	u, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		return UserProfile{}, ErrInvalidCredentials
	}
	return UserProfile{ID: u.ID, Username: u.Username}, nil
}

func (s *AuthService) NewSession(ctx context.Context, userID string) (token string, expiresAt time.Time, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	token = hex.EncodeToString(b)
	expiresAt = time.Now().Add(SessionDuration)
	if err := s.Sessions.Insert(ctx, token, userID, expiresAt); err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}

func (s *AuthService) ValidateSession(ctx context.Context, token string) (userID string, err error) {
	if token == "" {
		return "", ErrInvalidCredentials
	}
	uid, exp, err := s.Sessions.Get(ctx, token)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if time.Now().After(exp) {
		_ = s.Sessions.Delete(ctx, token)
		return "", errors.New(usermsg.SessionExpired)
	}
	return uid, nil
}

func (s *AuthService) EnsureTreeOwner(ctx context.Context, userID, treeID string) error {
	t, err := s.Trees.Get(ctx, treeID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if t.UserID != userID {
		return ErrForbidden
	}
	return nil
}
