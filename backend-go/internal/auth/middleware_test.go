package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

func TestAuthenticateMiddleware(t *testing.T) {
	ctx := context.Background()
	svc, tx := newService(t)
	valid := register(t, svc, "jane@example.com")
	expired := register(t, svc, "old@example.com")
	banned := register(t, svc, "banned@example.com")
	bannedBearer := register(t, svc, "banned-bearer@example.com")
	_, err := tx.Exec(ctx, "UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1", expired.User.ID)
	require.NoError(t, err)
	ban("banned@example.com")(t, tx)
	ban("banned-bearer@example.com")(t, tx)
	h := auth.NewHandler(svc, auth.CookieConfig{Secure: true})

	tests := []struct {
		name    string
		header  string
		cookie  string
		want    bool
		cleared bool
		banned  bool
	}{
		{name: "no token"},
		{name: "bearer", header: "Bearer " + valid.Token, want: true},
		{name: "bearer lowercase scheme", header: "bearer " + valid.Token, want: true},
		{name: "cookie", cookie: valid.Token, want: true},
		{name: "bearer wins over cookie", header: "Bearer " + valid.Token, cookie: "garbage", want: true},
		{name: "basic scheme", header: "Basic " + valid.Token},
		{name: "unknown bearer", header: "Bearer garbage"},
		{name: "expired bearer", header: "Bearer " + expired.Token},
		{name: "unknown cookie", cookie: "garbage", cleared: true},
		{name: "expired cookie", cookie: expired.Token, cleared: true},
		{name: "banned cookie", cookie: banned.Token, cleared: true, banned: true},
		{name: "banned bearer", header: "Bearer " + bannedBearer.Token, banned: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got identity.Identity
			var ok, called bool
			srv := h.Authenticate(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				called = true
				got, ok = identity.From(r.Context())
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if tt.banned {
				assert.False(t, called)
				assert.Equal(t, http.StatusForbidden, rec.Code)
				assert.JSONEq(t, `{"code":"USER_BANNED","message":"User is banned"}`, rec.Body.String())
			}
			require.Equal(t, tt.want, ok)
			if tt.want {
				assert.Equal(t, identity.Identity{UserID: valid.User.ID, Role: "user"}, got)
			}
			if tt.cleared {
				assertClearedCookies(t, rec)
			} else {
				assert.Empty(t, rec.Result().Cookies())
			}
		})
	}
}

func TestAuthenticateMiddlewareRenews(t *testing.T) {
	for _, tt := range []struct {
		name    string
		cookie  bool
		cookies bool
	}{
		{name: "cookie", cookie: true, cookies: true},
		{name: "bearer"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc, tx := newService(t)
			sess := register(t, svc, "jane@example.com")
			_, err := tx.Exec(context.Background(), "UPDATE sessions SET expires_at = now() + interval '600 hours'")
			require.NoError(t, err)
			srv := auth.NewHandler(svc, auth.CookieConfig{Secure: true}).Authenticate(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie {
				req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sess.Token})
			} else {
				req.Header.Set("Authorization", "Bearer "+sess.Token)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			expiresAt := sessionExpiresAt(t, tx, sess.Token)
			assert.WithinDuration(t, time.Now().Add(testConfig.SessionTTL), expiresAt, time.Minute)
			if !tt.cookies {
				assert.Empty(t, rec.Result().Cookies())
				return
			}
			assertAuthCookies(t, rec)
			assert.Equal(t, sess.Token, cookieValue(rec, auth.SessionCookie), "token is not rotated")
			assert.WithinDuration(t, expiresAt, rec.Result().Cookies()[0].Expires, time.Second)
		})
	}
}
