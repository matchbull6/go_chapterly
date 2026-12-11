package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/netip"
	"runtime"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

const (
	usernameAttempts   = 5
	uniqueViolation    = "23505"
	emailConstraint    = "users_email_key"
	usernameConstraint = "users_username_key"
	maxRenewInterval   = 24 * time.Hour
	retireGrace        = time.Minute
)

var (
	errInvalidCredentials = apperr.New(apperr.InvalidCredentials, "Invalid login or password")
	errNoSession          = errors.New("session not found")
	errUserBanned         = apperr.New(apperr.UserBanned, "User is banned")
)

type DB interface {
	db.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Config struct {
	SessionTTL    time.Duration
	SessionMaxAge time.Duration
	Password      PasswordParams
}

type Service struct {
	db          DB
	q           *db.Queries
	cfg         Config
	passwords   *passwordHasher
	dummyHash   string
	newUsername func() string
}

func NewService(conn DB, cfg Config) (*Service, error) {
	passwords := newPasswordHasher(cfg.Password, runtime.NumCPU())
	dummyHash, err := passwords.hash(context.Background(), "dummy password")
	if err != nil {
		return nil, fmt.Errorf("dummy hash: %w", err)
	}
	return &Service{
		db:          conn,
		q:           db.New(conn),
		cfg:         cfg,
		passwords:   passwords,
		dummyHash:   dummyHash,
		newUsername: newUsername,
	}, nil
}

type Client struct {
	UserAgent    string
	IP           *netip.Addr
	SessionToken string
}

type Session struct {
	User      db.User
	Token     string
	ExpiresAt time.Time
}

type Access struct {
	identity.Identity
	ExpiresAt time.Time
	Renewed   bool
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
	params, err := s.newUserParams(ctx, p)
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
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Session{}, fmt.Errorf("get user: %w", err)
	}

	hasPassword := err == nil && user.PasswordHash != nil
	hash := s.dummyHash
	if hasPassword {
		hash = *user.PasswordHash
	}
	ok, err := s.passwords.verify(ctx, hash, p.Password)
	if err != nil {
		return Session{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok || !hasPassword {
		return Session{}, errInvalidCredentials
	}

	if user.IsBanned {
		return Session{}, errUserBanned
	}

	var sess Session
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.UpdateLastLogin(ctx, user.ID); err != nil {
			return fmt.Errorf("update last login: %w", err)
		}
		sess, err = s.startSession(ctx, q, user, c)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Access, error) {
	now := time.Now()
	row, err := s.q.GetSessionAccess(ctx, db.GetSessionAccessParams{
		TokenHash:    hashToken(token),
		CreatedAfter: now.Add(-s.cfg.SessionMaxAge),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Access{}, errNoSession
	}
	if err != nil {
		return Access{}, fmt.Errorf("get session: %w", err)
	}

	if row.IsBanned {
		if err := s.q.DeleteUserSessions(ctx, row.UserID); err != nil {
			slog.WarnContext(ctx, "delete banned user sessions", "err", err)
		}
		return Access{}, errUserBanned
	}

	access := Access{
		UserID:    row.UserID,
		Role:      row.Role,
		ExpiresAt: row.ExpiresAt,
	}
	renewInterval := min(maxRenewInterval, s.cfg.SessionTTL/2)
	renewed := now.Add(s.cfg.SessionTTL)
	if limit := row.CreatedAt.Add(s.cfg.SessionMaxAge); renewed.After(limit) {
		renewed = limit
	}
	if renewed.Sub(row.ExpiresAt) <= renewInterval {
		return access, nil
	}

	n, err := s.q.ExtendSession(ctx, db.ExtendSessionParams{ID: row.ID, ExpiresAt: renewed})
	if err != nil {
		slog.WarnContext(ctx, "extend session", "err", err)
		return access, nil
	}
	if n == 0 {
		return access, nil
	}
	access.ExpiresAt = renewed
	access.Renewed = true
	return access, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.q.DeleteSessionByHash(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Service) newUserParams(ctx context.Context, p RegisterParams) (db.CreateUserParams, error) {
	displayName := strings.TrimSpace(p.DisplayName)
	if displayName == "" {
		return db.CreateUserParams{}, apperr.Invalid("display_name", apperr.FieldRequired())
	}

	passwordHash, err := s.passwords.hash(ctx, p.Password)
	if err != nil {
		return db.CreateUserParams{}, fmt.Errorf("hash password: %w", err)
	}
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
	if c.SessionToken != "" {
		err := q.RetireSession(ctx, db.RetireSessionParams{
			TokenHash: hashToken(c.SessionToken),
			ExpiresAt: now.Add(retireGrace),
		})
		if err != nil {
			return Session{}, fmt.Errorf("retire previous session: %w", err)
		}
	}

	token := newSessionToken()
	expiresAt := now.Add(s.cfg.SessionTTL)
	err := q.CreateSession(ctx, db.CreateSessionParams{
		UserID:    user.ID,
		TokenHash: hashToken(token),
		UserAgent: c.UserAgent,
		IP:        c.IP,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{User: user, Token: token, ExpiresAt: expiresAt}, nil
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
