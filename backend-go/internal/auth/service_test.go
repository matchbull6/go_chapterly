package auth_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/netip"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

var testConfig = auth.Config{
	SessionTTL:    720 * time.Hour,
	SessionMaxAge: 8760 * time.Hour,
	Password:      auth.PasswordParams{Memory: 64, Time: 1, Threads: 1},
}

var testClient = func() auth.Client {
	ip := netip.MustParseAddr("192.0.2.1")
	return auth.Client{UserAgent: "test-agent", IP: &ip}
}()

func newService(t *testing.T) (*auth.Service, pgx.Tx) {
	tx := testdb.Tx(t)
	svc, err := auth.NewService(tx, testConfig)
	require.NoError(t, err)
	return svc, tx
}

func register(t *testing.T, svc *auth.Service, email string) auth.Session {
	t.Helper()
	sess, err := svc.Register(context.Background(), auth.RegisterParams{
		DisplayName: "Jane Doe",
		Email:       email,
		Password:    "secret123",
	}, testClient)
	require.NoError(t, err)
	return sess
}

func TestRegister(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)

	sess, err := svc.Register(ctx, auth.RegisterParams{
		DisplayName: "  Jane Doe  ",
		Email:       "jane@example.com",
		Password:    "secret123",
	}, testClient)
	require.NoError(t, err)

	user := sess.User
	assert.Regexp(t, regexp.MustCompile(`^id\d{9}$`), user.Username)
	assert.Equal(t, "Jane Doe", user.DisplayName)
	assert.Equal(t, "jane@example.com", user.Email)
	assert.Equal(t, "user", user.Role)
	require.NotNil(t, user.PasswordHash)
	assert.Regexp(t, `^\$argon2id\$v=19\$m=64,t=1,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`, *user.PasswordHash)

	assertSession(t, svc, tx, sess)
}

func TestRegisterEmailTaken(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	register(t, svc, "taken@example.com")

	_, err := svc.Register(ctx, auth.RegisterParams{DisplayName: "B", Email: "TAKEN@example.com", Password: "secret123"}, testClient)
	assert.Equal(t, apperr.Conflict, appError(t, err).Code)
}

func TestRegisterUsernameTaken(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	_, err := db.New(tx).CreateUser(ctx, db.CreateUserParams{Username: "taken", DisplayName: "A", Email: "a@example.com"})
	require.NoError(t, err)

	names := []string{"taken", "TAKEN", "free"}
	auth.SetNewUsername(svc, func() string {
		name := names[0]
		names = names[1:]
		return name
	})

	sess := register(t, svc, "jane@example.com")
	assert.Equal(t, "free", sess.User.Username)
	assertSession(t, svc, tx, sess)
}

func TestRegisterNoFreeUsername(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	_, err := db.New(tx).CreateUser(ctx, db.CreateUserParams{Username: "taken", DisplayName: "A", Email: "a@example.com"})
	require.NoError(t, err)
	auth.SetNewUsername(svc, func() string { return "taken" })

	_, err = svc.Register(ctx, auth.RegisterParams{DisplayName: "Jane", Email: "jane@example.com", Password: "secret123"}, testClient)
	require.Error(t, err)

	_, err = db.New(tx).GetUserByLogin(ctx, "jane@example.com")
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestRegisterInvalid(t *testing.T) {
	tests := []struct {
		name   string
		params auth.RegisterParams
		want   string
	}{
		{
			name:   "blank display name",
			params: auth.RegisterParams{DisplayName: "   ", Email: "a@example.com", Password: "secret123"},
			want:   `{"display_name":{"code":"required"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newService(t)
			_, err := svc.Register(context.Background(), tt.params, testClient)
			appErr := appError(t, err)
			assert.Equal(t, apperr.Validation, appErr.Code)
			got, err := json.Marshal(appErr.Fields)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	registered := register(t, svc, "jane@example.com")

	for _, login := range []string{"JANE@example.com", strings.ToUpper(registered.User.Username)} {
		sess, err := svc.Login(ctx, auth.LoginParams{Login: login, Password: "secret123"}, testClient)
		require.NoError(t, err, login)
		assert.Equal(t, registered.User.ID, sess.User.ID)
		assertSession(t, svc, tx, sess)
	}

	user, err := db.New(tx).GetUserByID(ctx, registered.User.ID)
	require.NoError(t, err)
	assert.NotNil(t, user.LastLoginAt)
}

func TestLoginUnicodePassword(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	composed := strings.Repeat("й👨‍👩‍👧", 18) + "пароль"
	decomposed := strings.ReplaceAll(composed, "й", "й")
	require.NotEqual(t, composed, decomposed)

	registered, err := svc.Register(ctx, auth.RegisterParams{DisplayName: "Jane", Email: "jane@example.com", Password: composed}, testClient)
	require.NoError(t, err)

	sess, err := svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: decomposed}, testClient)
	require.NoError(t, err)
	assert.Equal(t, registered.User.ID, sess.User.ID)

	_, err = svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: composed + "!"}, testClient)
	assert.Equal(t, apperr.InvalidCredentials, appError(t, err).Code)
}

func TestLoginFailures(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T, tx pgx.Tx)
		login    string
		password string
		code     apperr.Code
	}{
		{name: "wrong password", login: "jane@example.com", password: "wrong-password", code: apperr.InvalidCredentials},
		{name: "unknown login", login: "nobody@example.com", password: "secret123", code: apperr.InvalidCredentials},
		{
			name:     "banned",
			setup:    ban("jane@example.com"),
			login:    "jane@example.com",
			password: "secret123",
			code:     apperr.UserBanned,
		},
		{
			name:     "banned with wrong password",
			setup:    ban("jane@example.com"),
			login:    "jane@example.com",
			password: "wrong-password",
			code:     apperr.InvalidCredentials,
		},
		{
			name: "user without password",
			setup: func(t *testing.T, tx pgx.Tx) {
				_, err := db.New(tx).CreateUser(context.Background(), db.CreateUserParams{
					Username: "oauth_user", DisplayName: "OAuth", Email: "oauth@example.com",
				})
				require.NoError(t, err)
			},
			login:    "oauth@example.com",
			password: "secret123",
			code:     apperr.InvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, tx := newService(t)
			register(t, svc, "jane@example.com")
			if tt.setup != nil {
				tt.setup(t, tx)
			}

			_, err := svc.Login(context.Background(), auth.LoginParams{Login: tt.login, Password: tt.password}, testClient)
			assert.Equal(t, tt.code, appError(t, err).Code)
		})
	}
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE users SET role = 'moderator' WHERE id = $1", sess.User.ID)
	require.NoError(t, err)

	access, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err)
	assert.Equal(t, identity.Identity{UserID: sess.User.ID, Role: "moderator"}, access.Identity, "role comes from the database")
	assert.False(t, access.Renewed, "fresh session")
	assert.WithinDuration(t, sess.ExpiresAt, access.ExpiresAt, time.Millisecond)
}

func TestAuthenticateRenews(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET expires_at = now() + interval '600 hours'")
	require.NoError(t, err)

	access, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err)
	assert.True(t, access.Renewed)
	assert.WithinDuration(t, time.Now().Add(testConfig.SessionTTL), access.ExpiresAt, time.Minute)
	assert.WithinDuration(t, access.ExpiresAt, sessionExpiresAt(t, tx, sess.Token), time.Millisecond)

	again, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err)
	assert.False(t, again.Renewed, "renewed at most once a day")
}

func TestAuthenticateRenewsLastMinute(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET expires_at = now() + interval '30 seconds'")
	require.NoError(t, err)

	access, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err)
	assert.True(t, access.Renewed)
	assert.WithinDuration(t, time.Now().Add(testConfig.SessionTTL), sessionExpiresAt(t, tx, sess.Token), 5*time.Second)
}

func TestAuthenticateRenewsUpToMaxAge(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET created_at = now() - interval '8700 hours', expires_at = now() + interval '1 hour'")
	require.NoError(t, err)
	var createdAt time.Time
	require.NoError(t, tx.QueryRow(ctx, "SELECT created_at FROM sessions").Scan(&createdAt))

	access, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err)
	assert.True(t, access.Renewed)
	limit := createdAt.Add(testConfig.SessionMaxAge)
	assert.WithinDuration(t, limit, access.ExpiresAt, time.Millisecond)
	assert.WithinDuration(t, limit, sessionExpiresAt(t, tx, sess.Token), time.Millisecond)
}

func TestAuthenticateFailures(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, tx pgx.Tx)
		token string
	}{
		{name: "unknown token", token: "unknown"},
		{
			name: "expired",
			setup: func(t *testing.T, tx pgx.Tx) {
				_, err := tx.Exec(context.Background(), "UPDATE sessions SET expires_at = now() - interval '1 minute'")
				require.NoError(t, err)
			},
		},
		{
			name: "older than max age",
			setup: func(t *testing.T, tx pgx.Tx) {
				_, err := tx.Exec(context.Background(), "UPDATE sessions SET created_at = now() - interval '8761 hours'")
				require.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, tx := newService(t)
			sess := register(t, svc, "jane@example.com")
			if tt.setup != nil {
				tt.setup(t, tx)
			}

			token := sess.Token
			if tt.token != "" {
				token = tt.token
			}
			_, err := svc.Authenticate(context.Background(), token)
			assert.ErrorIs(t, err, auth.ErrNoSession)
		})
	}
}

func TestAuthenticateBanned(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, testClient)
	require.NoError(t, err)
	ban("jane@example.com")(t, tx)

	_, err = svc.Authenticate(ctx, sess.Token)
	assert.Equal(t, apperr.UserBanned, appError(t, err).Code)
	assert.Zero(t, countSessions(t, tx, sess.User.ID), "all sessions of the user are deleted")
}

func TestAuthenticateBannedDeleteFails(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	svc, err := auth.NewService(execHook{
		Tx:     tx,
		query:  "DeleteUserSessions",
		before: func(context.Context, pgx.Tx) error { return errors.New("boom") },
	}, testConfig)
	require.NoError(t, err)
	sess := register(t, svc, "jane@example.com")
	ban("jane@example.com")(t, tx)

	_, err = svc.Authenticate(ctx, sess.Token)
	assert.Equal(t, apperr.UserBanned, appError(t, err).Code)
}

type execHook struct {
	pgx.Tx
	query  string
	before func(ctx context.Context, tx pgx.Tx) error
}

func (h execHook) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.HasPrefix(sql, "-- name: "+h.query+" ") {
		if err := h.before(ctx, h.Tx); err != nil {
			return pgconn.CommandTag{}, err
		}
	}
	return h.Tx.Exec(ctx, sql, args...)
}

func TestAuthenticateRenewalFailure(t *testing.T) {
	tests := []struct {
		name   string
		before func(ctx context.Context, tx pgx.Tx) error
	}{
		{
			name:   "update fails",
			before: func(context.Context, pgx.Tx) error { return errors.New("boom") },
		},
		{
			name: "session deleted meanwhile",
			before: func(ctx context.Context, tx pgx.Tx) error {
				_, err := tx.Exec(ctx, "DELETE FROM sessions")
				return err
			},
		},
		{
			name: "session retired meanwhile",
			before: func(ctx context.Context, tx pgx.Tx) error {
				_, err := tx.Exec(ctx, "UPDATE sessions SET retired_at = now(), expires_at = now() + interval '30 seconds'")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tx := testdb.Tx(t)
			svc, err := auth.NewService(execHook{Tx: tx, query: "ExtendSession", before: tt.before}, testConfig)
			require.NoError(t, err)
			sess := register(t, svc, "jane@example.com")
			_, err = tx.Exec(ctx, "UPDATE sessions SET expires_at = now() + interval '600 hours'")
			require.NoError(t, err)

			access, err := svc.Authenticate(ctx, sess.Token)
			require.NoError(t, err, "renewal is best effort")
			assert.False(t, access.Renewed)
			assert.Equal(t, sess.User.ID, access.UserID)
			if tt.name == "session retired meanwhile" {
				assert.WithinDuration(t, time.Now().Add(30*time.Second), sessionExpiresAt(t, tx, sess.Token), 5*time.Second,
					"retired session keeps its grace expiry")
			}
		})
	}
}

func TestLoginRetiresSession(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")

	client := testClient
	client.SessionToken = sess.Token
	next, err := svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, client)
	require.NoError(t, err)

	assert.WithinDuration(t, time.Now().Add(time.Minute), sessionExpiresAt(t, tx, sess.Token), 5*time.Second,
		"previous session expires after a short grace")
	access, err := svc.Authenticate(ctx, sess.Token)
	require.NoError(t, err, "in-flight requests with the previous cookie still pass")
	assert.False(t, access.Renewed, "retired session is not renewed")
	assert.WithinDuration(t, time.Now().Add(time.Minute), sessionExpiresAt(t, tx, sess.Token), 5*time.Second)

	_, err = svc.Authenticate(ctx, next.Token)
	assert.NoError(t, err)
}

func TestLoginKeepsShorterSessionExpiry(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET expires_at = now() + interval '10 seconds'")
	require.NoError(t, err)
	before := sessionExpiresAt(t, tx, sess.Token)

	client := testClient
	client.SessionToken = sess.Token
	_, err = svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, client)
	require.NoError(t, err)

	assert.True(t, sessionExpiresAt(t, tx, sess.Token).Equal(before))
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	other, err := svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, testClient)
	require.NoError(t, err)

	require.NoError(t, svc.Logout(ctx, sess.Token))
	assert.Equal(t, 1, countSessions(t, tx, sess.User.ID), "other device stays logged in")

	_, err = svc.Authenticate(ctx, sess.Token)
	assert.ErrorIs(t, err, auth.ErrNoSession)
	_, err = svc.Authenticate(ctx, other.Token)
	assert.NoError(t, err)

	assert.NoError(t, svc.Logout(ctx, sess.Token), "repeated logout")
	assert.NoError(t, svc.Logout(ctx, ""), "no token")
}

func TestDeleteExpiredSessions(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	expired := register(t, svc, "old@example.com")
	alive := register(t, svc, "jane@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1", expired.User.ID)
	require.NoError(t, err)

	require.NoError(t, svc.DeleteExpiredSessions(ctx))
	assert.Equal(t, 0, countSessions(t, tx, expired.User.ID))
	assert.Equal(t, 1, countSessions(t, tx, alive.User.ID))
}

func ban(email string) func(t *testing.T, tx pgx.Tx) {
	return func(t *testing.T, tx pgx.Tx) {
		_, err := tx.Exec(context.Background(), "UPDATE users SET is_banned = true WHERE email = $1", email)
		require.NoError(t, err)
	}
}

func assertSession(t *testing.T, svc *auth.Service, tx pgx.Tx, sess auth.Session) {
	t.Helper()

	access, err := svc.Authenticate(context.Background(), sess.Token)
	require.NoError(t, err)
	assert.Equal(t, sess.User.ID, access.UserID)
	assert.WithinDuration(t, time.Now().Add(testConfig.SessionTTL), sess.ExpiresAt, time.Minute)

	var userAgent string
	var ip netip.Addr
	err = tx.QueryRow(context.Background(),
		"SELECT user_agent, ip FROM sessions WHERE user_id = $1 AND token_hash = $2",
		sess.User.ID, tokenHash(sess.Token),
	).Scan(&userAgent, &ip)
	require.NoError(t, err)
	assert.Equal(t, testClient.UserAgent, userAgent)
	assert.Equal(t, *testClient.IP, ip)
}

func sessionExpiresAt(t *testing.T, tx pgx.Tx, token string) time.Time {
	t.Helper()
	var expiresAt time.Time
	err := tx.QueryRow(context.Background(), "SELECT expires_at FROM sessions WHERE token_hash = $1", tokenHash(token)).Scan(&expiresAt)
	require.NoError(t, err)
	return expiresAt
}

func tokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func countSessions(t *testing.T, tx pgx.Tx, userID uuid.UUID) int {
	t.Helper()
	var n int
	err := tx.QueryRow(context.Background(), "SELECT count(*) FROM sessions WHERE user_id = $1", userID).Scan(&n)
	require.NoError(t, err)
	return n
}

func appError(t *testing.T, err error) *apperr.Error {
	t.Helper()
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr), "want *apperr.Error, got %v", err)
	return appErr
}
