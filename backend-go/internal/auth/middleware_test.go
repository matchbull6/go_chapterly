package auth_test

import (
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

func signToken(t *testing.T, secret []byte, method jwt.SigningMethod, claims auth.Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(secret)
	require.NoError(t, err)
	return token
}

func validClaims(userID string) auth.Claims {
	now := time.Now()
	return auth.Claims{
		Role:      "moderator",
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}
}

func TestAuthenticate(t *testing.T) {
	svc, err := auth.NewService(nil, testConfig)
	require.NoError(t, err)

	userID := uuid.New()
	valid := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS256, validClaims(userID.String()))

	expiredClaims := validClaims(userID.String())
	expiredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	expired := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS256, expiredClaims)

	foreign := signToken(t, []byte("another-secret-another-secret-123"), jwt.SigningMethodHS256, validClaims(userID.String()))
	hs512 := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS512, validClaims(userID.String()))
	badSubject := signToken(t, testConfig.JWTSecret, jwt.SigningMethodHS256, validClaims("not-a-uuid"))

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
		{name: "subject is not uuid", header: "Bearer " + badSubject},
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
				assert.Equal(t, identity.Identity{UserID: userID, Role: "moderator"}, got)
			}
		})
	}
}
