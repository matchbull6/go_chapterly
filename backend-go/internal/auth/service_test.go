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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

var testConfig = auth.Config{
	JWTSecret:  []byte("test-secret-test-secret-test-secret"),
	AccessTTL:  15 * time.Minute,
	RefreshTTL: 720 * time.Hour,
	Password:   auth.PasswordParams{Memory: 64, Time: 1, Threads: 1},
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

func TestRefresh(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	registered := register(t, svc, "jane@example.com")

	sess, err := svc.Refresh(ctx, registered.RefreshToken, testClient)
	require.NoError(t, err)
	assert.Equal(t, registered.User.ID, sess.User.ID)
	assert.NotEqual(t, registered.RefreshToken, sess.RefreshToken)
	assertSession(t, svc, tx, sess)
	assert.Equal(t, 1, countSessions(t, tx, sess.User.ID))

	_, err = svc.Refresh(ctx, registered.RefreshToken, testClient)
	assert.Equal(t, apperr.Unauthorized, appError(t, err).Code, "old token is rotated")
}

func TestRefreshFailures(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T, tx pgx.Tx)
		token    func(sess auth.Session) string
		code     apperr.Code
		sessions int
	}{
		{
			name:     "empty token",
			token:    func(auth.Session) string { return "" },
			code:     apperr.Unauthorized,
			sessions: 2,
		},
		{
			name:     "unknown token",
			token:    func(auth.Session) string { return "unknown" },
			code:     apperr.Unauthorized,
			sessions: 2,
		},
		{
			name: "expired",
			setup: func(t *testing.T, tx pgx.Tx) {
				_, err := tx.Exec(context.Background(), "UPDATE sessions SET expires_at = now() - interval '1 minute'")
				require.NoError(t, err)
			},
			code:     apperr.Unauthorized,
			sessions: 1,
		},
		{
			name:     "banned",
			setup:    ban("jane@example.com"),
			code:     apperr.UserBanned,
			sessions: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, tx := newService(t)
			sess := register(t, svc, "jane@example.com")
			_, err := svc.Login(context.Background(), auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, testClient)
			require.NoError(t, err)
			if tt.setup != nil {
				tt.setup(t, tx)
			}

			token := sess.RefreshToken
			if tt.token != nil {
				token = tt.token(sess)
			}
			_, err = svc.Refresh(context.Background(), token, testClient)
			assert.Equal(t, tt.code, appError(t, err).Code)
			assert.Equal(t, tt.sessions, countSessions(t, tx, sess.User.ID))
		})
	}
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	sess := register(t, svc, "jane@example.com")
	other, err := svc.Login(ctx, auth.LoginParams{Login: "jane@example.com", Password: "secret123"}, testClient)
	require.NoError(t, err)

	require.NoError(t, svc.Logout(ctx, sess.RefreshToken))
	assert.Equal(t, 1, countSessions(t, tx, sess.User.ID), "other device stays logged in")

	_, err = svc.Refresh(ctx, sess.RefreshToken, testClient)
	assert.Equal(t, apperr.Unauthorized, appError(t, err).Code)
	_, err = svc.Refresh(ctx, other.RefreshToken, testClient)
	assert.NoError(t, err)

	assert.NoError(t, svc.Logout(ctx, sess.RefreshToken), "repeated logout")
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

func TestParseAccessTokenRejects(t *testing.T) {
	svc, _ := newService(t)
	sess := register(t, svc, "jane@example.com")

	otherCfg := testConfig
	otherCfg.JWTSecret = []byte("another-secret-another-secret-123")
	other, err := auth.NewService(nil, otherCfg)
	require.NoError(t, err)
	_, err = other.ParseAccessToken(sess.AccessToken)
	assert.Error(t, err, "foreign signature")

	expiredCfg := testConfig
	expiredCfg.AccessTTL = -time.Minute
	expired, err := auth.NewService(testdb.Tx(t), expiredCfg)
	require.NoError(t, err)
	expiredSess := register(t, expired, "old@example.com")
	_, err = svc.ParseAccessToken(expiredSess.AccessToken)
	assert.Error(t, err, "expired")

	parts := strings.Split(sess.AccessToken, ".")
	_, err = svc.ParseAccessToken(parts[0] + "." + parts[1] + ".")
	assert.Error(t, err, "missing signature")
}

func ban(email string) func(t *testing.T, tx pgx.Tx) {
	return func(t *testing.T, tx pgx.Tx) {
		_, err := tx.Exec(context.Background(), "UPDATE users SET is_banned = true WHERE email = $1", email)
		require.NoError(t, err)
	}
}

func assertSession(t *testing.T, svc *auth.Service, tx pgx.Tx, sess auth.Session) {
	t.Helper()

	userID, err := svc.ParseAccessToken(sess.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, sess.User.ID, userID)
	assert.WithinDuration(t, time.Now().Add(testConfig.AccessTTL), sess.AccessExpiresAt, time.Minute)

	hash := sha256.Sum256([]byte(sess.RefreshToken))
	var userAgent string
	var ip netip.Addr
	err = tx.QueryRow(context.Background(),
		"SELECT user_agent, ip FROM sessions WHERE user_id = $1 AND refresh_token_hash = $2",
		sess.User.ID, hash[:],
	).Scan(&userAgent, &ip)
	require.NoError(t, err)
	assert.Equal(t, testClient.UserAgent, userAgent)
	assert.Equal(t, *testClient.IP, ip)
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
