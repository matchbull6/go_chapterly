package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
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

var (
	errInvalidCredentials = apperr.New(apperr.InvalidCredentials, "Invalid login or password")
	errInvalidSession     = apperr.New(apperr.Unauthorized, "Session is invalid or expired")
	errUserBanned         = apperr.New(apperr.UserBanned, "User is banned")
)

type DB interface {
	db.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Config struct {
	JWTSecret    []byte
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	PasswordCost int
}

type Service struct {
	db          DB
	q           *db.Queries
	cfg         Config
	dummyHash   []byte
	newUsername func() string
}

func NewService(conn DB, cfg Config) (*Service, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("dummy password"), cfg.PasswordCost)
	if err != nil {
		return nil, fmt.Errorf("dummy hash: %w", err)
	}
	return &Service{db: conn, q: db.New(conn), cfg: cfg, dummyHash: dummyHash, newUsername: newUsername}, nil
}

type Client struct {
	UserAgent string
	IP        *netip.Addr
}

type Session struct {
	User             db.User
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type RegisterParams struct {
	DisplayName string
	Email       string
	Password    string
}

type LoginParams struct {
	Login    string
	Password string
}

func (s *Service) Register(ctx context.Context, p RegisterParams, c Client) (Session, error) {
	params, err := s.newUserParams(p)
	if err != nil {
		return Session{}, err
	}

	var sess Session
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		user, err := s.createUser(ctx, tx, params)
		if err != nil {
			return err
		}
		sess, err = s.startSession(ctx, s.q.WithTx(tx), user, c)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Service) Login(ctx context.Context, p LoginParams, c Client) (Session, error) {
	user, err := s.q.GetUserByLogin(ctx, p.Login)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(p.Password))
		return Session{}, errInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("get user: %w", err)
	}

	hash := s.dummyHash
	if user.PasswordHash != nil {
		hash = []byte(*user.PasswordHash)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(p.Password)); err != nil || user.PasswordHash == nil {
		return Session{}, errInvalidCredentials
	}

	if user.IsBanned {
		return Session{}, errUserBanned
	}

	if err := s.q.UpdateLastLogin(ctx, user.ID); err != nil {
		return Session{}, fmt.Errorf("update last login: %w", err)
	}
	return s.startSession(ctx, s.q, user, c)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string, c Client) (Session, error) {
	if refreshToken == "" {
		return Session{}, errInvalidSession
	}

	var sess Session
	var rejected error
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		old, err := q.DeleteSessionByHash(ctx, hashToken(refreshToken))
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalidSession
		}
		if err != nil {
			return fmt.Errorf("delete session: %w", err)
		}
		if !old.ExpiresAt.After(time.Now()) {
			rejected = errInvalidSession
			return nil
		}

		user, err := q.GetUserByID(ctx, old.UserID)
		if err != nil {
			return fmt.Errorf("get user: %w", err)
		}
		if user.IsBanned {
			rejected = errUserBanned
			return q.DeleteUserSessions(ctx, user.ID)
		}

		sess, err = s.startSession(ctx, q, user, c)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if rejected != nil {
		return Session{}, rejected
	}
	return sess, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	_, err := s.q.DeleteSessionByHash(ctx, hashToken(refreshToken))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Service) newUserParams(p RegisterParams) (db.CreateUserParams, error) {
	displayName := strings.TrimSpace(p.DisplayName)
	if displayName == "" {
		return db.CreateUserParams{}, apperr.Invalid("display_name", "is required")
	}
	if len(p.Password) > maxPasswordBytes {
		return db.CreateUserParams{}, apperr.Invalid("password", fmt.Sprintf("must be at most %d bytes", maxPasswordBytes))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), s.cfg.PasswordCost)
	if err != nil {
		return db.CreateUserParams{}, fmt.Errorf("hash password: %w", err)
	}
	passwordHash := string(hash)
	return db.CreateUserParams{DisplayName: displayName, Email: p.Email, PasswordHash: &passwordHash}, nil
}

func (s *Service) DeleteExpiredSessions(ctx context.Context) error {
	n, err := s.q.DeleteExpiredSessions(ctx)
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "expired sessions deleted", "count", n)
	}
	return nil
}

func (s *Service) createUser(ctx context.Context, tx pgx.Tx, params db.CreateUserParams) (db.User, error) {
	for range usernameAttempts {
		params.Username = s.newUsername()
		var user db.User
		err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
			var err error
			user, err = s.q.WithTx(sp).CreateUser(ctx, params)
			return err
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

func (s *Service) startSession(ctx context.Context, q *db.Queries, user db.User, c Client) (Session, error) {
	now := time.Now()
	accessToken, accessExpiresAt, err := s.newAccessToken(user, now)
	if err != nil {
		return Session{}, err
	}

	refreshToken := newRefreshToken()
	refreshExpiresAt := now.Add(s.cfg.RefreshTTL)
	err = q.CreateSession(ctx, db.CreateSessionParams{
		UserID:           user.ID,
		RefreshTokenHash: hashToken(refreshToken),
		UserAgent:        c.UserAgent,
		IP:               c.IP,
		ExpiresAt:        refreshExpiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}

	return Session{
		User:             user,
		AccessToken:      accessToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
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
