package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

func signToken(t *testing.T, secret []byte, method jwt.SigningMethod, subject string, ttl time.Duration) string {
	t.Helper()
	now := time.Now()
	token, err := jwt.NewWithClaims(method, jwt.RegisteredClaims{
		Subject:   subject,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}).SignedString(secret)
	require.NoError(t, err)
	return token
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	user := register(t, svc, "jane@example.com").User
	banned := register(t, svc, "banned@example.com").User
	_, err := tx.Exec(ctx, "UPDATE users SET role = 'moderator' WHERE id = $1", user.ID)
	require.NoError(t, err)
	ban("banned@example.com")(t, tx)

	sign := func(subject string) string {
		return signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS256, subject, time.Minute)
	}
	valid := sign(user.ID.String())
	expired := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS256, user.ID.String(), -time.Minute)
	foreign := signToken(t, []byte("another-secret-another-secret-123"), jwt.SigningMethodHS256, user.ID.String(), time.Minute)
	hs512 := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS512, user.ID.String(), time.Minute)

	tests := []struct {
		name   string
		header string
		cookie string
		want   bool
	}{
		{name: "no token"},
		{name: "bearer", header: "Bearer " + valid, want: true},
		{name: "bearer lowercase scheme", header: "bearer " + valid, want: true},
		{name: "cookie", cookie: valid, want: true},
		{name: "bearer wins over cookie", header: "Bearer " + valid, cookie: expired, want: true},
		{name: "basic scheme", header: "Basic " + valid},
		{name: "expired", header: "Bearer " + expired},
		{name: "foreign signature", header: "Bearer " + foreign},
		{name: "other algorithm", header: "Bearer " + hs512},
		{name: "subject is not uuid", header: "Bearer " + sign("not-a-uuid")},
		{name: "unknown user", header: "Bearer " + sign(uuid.NewString())},
		{name: "banned user", header: "Bearer " + sign(banned.ID.String())},
		{name: "garbage", cookie: "garbage"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got identity.Identity
			var ok bool
			h := svc.Authenticate(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got, ok = identity.From(r.Context())
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: auth.AccessCookie, Value: tt.cookie})
			}
			h.ServeHTTP(httptest.NewRecorder(), req)

			require.Equal(t, tt.want, ok)
			if tt.want {
				assert.Equal(t, identity.Identity{UserID: user.ID, Role: "moderator"}, got, "role comes from the database")
			}
		})
	}
}
