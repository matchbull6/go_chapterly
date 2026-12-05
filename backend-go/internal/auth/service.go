package auth

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
)

const (
	PasswordCost       = 12
	maxPasswordBytes   = 72
	usernameAttempts   = 5
	uniqueViolation    = "23505"
	emailConstraint    = "users_email_key"
	usernameConstraint = "users_username_key"
)

type Service struct {
	q            *db.Queries
	passwordCost int
}

func NewService(q *db.Queries, passwordCost int) *Service {
	return &Service{q: q, passwordCost: passwordCost}
}

type RegisterParams struct {
	DisplayName string
	Email       string
	Password    string
}

func (s *Service) Register(ctx context.Context, p RegisterParams) (db.User, error) {
	displayName := strings.TrimSpace(p.DisplayName)
	if displayName == "" {
		return db.User{}, apperr.Invalid("display_name", "is required")
	}
	if len(p.Password) > maxPasswordBytes {
		return db.User{}, apperr.Invalid("password", fmt.Sprintf("must be at most %d bytes", maxPasswordBytes))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), s.passwordCost)
	if err != nil {
		return db.User{}, fmt.Errorf("hash password: %w", err)
	}
	passwordHash := string(hash)

	for range usernameAttempts {
		user, err := s.q.CreateUser(ctx, db.CreateUserParams{
			Username:     newUsername(),
			DisplayName:  displayName,
			Email:        p.Email,
			PasswordHash: &passwordHash,
		})
		if err == nil {
			return user, nil
		}
		switch violatedConstraint(err) {
		case emailConstraint:
			return db.User{}, apperr.New(apperr.Conflict, "Email is taken")
		case usernameConstraint:
			continue
		}
		return db.User{}, fmt.Errorf("create user: %w", err)
	}
	return db.User{}, fmt.Errorf("create user: no free username after %d attempts", usernameAttempts)
}

func newUsername() string {
	return fmt.Sprintf("id%09d", rand.IntN(1_000_000_000))
}

func violatedConstraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return pgErr.ConstraintName
	}
	return ""
}
