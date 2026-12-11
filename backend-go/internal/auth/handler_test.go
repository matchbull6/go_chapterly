package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

const refreshPath = "/api/v1/auth"

func newServer(t *testing.T) http.Handler {
	srv, _ := newServerTx(t)
	return srv
}

func newServerTx(t *testing.T) (http.Handler, pgx.Tx) {
	svc, tx := newService(t)
	h := auth.NewHandler(svc, auth.CookieConfig{Secure: true, RefreshPath: refreshPath})
	mux := http.NewServeMux()
	mux.Handle("POST /auth/register", httpx.HandleW(http.StatusCreated, h.Register))
	mux.Handle("POST /auth/login", httpx.HandleW(http.StatusOK, h.Login))
	mux.Handle("POST /auth/refresh", httpx.HandleW(http.StatusOK, h.Refresh))
	mux.Handle("POST /auth/logout", httpx.HandleW(http.StatusNoContent, h.Logout))
	return mux, tx
}

func postJSON(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	apitest.Check(t, req, rec)
	return rec
}

func TestRegisterHandler(t *testing.T) {
	srv := newServer(t)

	rec := postJSON(t, srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var body map[string]map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	user := body["user"]
	assert.NotEmpty(t, user["id"])
	assert.Regexp(t, `^id\d{9}$`, user["username"])
	assert.Equal(t, "John Doe", user["display_name"])
	assert.Equal(t, "john@example.com", user["email"])
	assert.Nil(t, user["avatar"])
	assert.Equal(t, "", user["bio"])
	assert.Equal(t, "user", user["role"])
	assert.NotEmpty(t, user["created_at"])
	assert.NotContains(t, user, "password_hash")
	assertAuthCookies(t, rec)

	rec = postJSON(t, srv, "/auth/register", `{"display_name":"Other","email":"JOHN@example.com","password":"secret123"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"code":"CONFLICT","message":"Email is taken"}`, rec.Body.String())
	assert.Empty(t, rec.Result().Cookies())
}

func TestRegisterHandlerValidation(t *testing.T) {
	rec := postJSON(t, newServer(t), "/auth/register", `{"display_name":"","email":"nope","password":"123"}`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{
		"code": "VALIDATION_ERROR",
		"message": "Validation failed",
		"fields": {
			"display_name": {"code": "required"},
			"email": {"code": "invalid_email"},
			"password": {"code": "too_short", "params": {"min": 8}}
		}
	}`, rec.Body.String())
}

func TestRegisterHandlerPasswordTooLong(t *testing.T) {
	body := `{"display_name":"Jane","email":"jane@example.com","password":"` + strings.Repeat("я", 129) + `"}`
	rec := postJSON(t, newServer(t), "/auth/register", body)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{
		"code": "VALIDATION_ERROR",
		"message": "Validation failed",
		"fields": {"password": {"code": "too_long", "params": {"max": 128}}}
	}`, rec.Body.String())
}

func TestRegisterHandlerPasswordControlCharacters(t *testing.T) {
	rec := postJSON(t, newServer(t), "/auth/register", `{"display_name":"Jane","email":"jane@example.com","password":"secret\r\n123"}`)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{
		"code": "VALIDATION_ERROR",
		"message": "Validation failed",
		"fields": {"password": {"code": "invalid"}}
	}`, rec.Body.String())
}

func TestAuthRequestErrorContract(t *testing.T) {
	h := auth.NewHandler(nil, auth.CookieConfig{})
	mux := http.NewServeMux()
	mux.Handle("POST /auth/register", httpx.HandleW(http.StatusCreated, h.Register))
	mux.Handle("POST /auth/login", httpx.HandleW(http.StatusOK, h.Login))

	for _, tt := range []struct {
		name, path, contentType, body string
		wantStatus                    int
		wantCode                      string
	}{
		{"register unknown field", "/auth/register", "application/json",
			`{"display_name":"Jane Doe","email":"jane@example.com","password":"secret123","extra":true}`,
			http.StatusBadRequest, "BAD_REQUEST"},
		{"register unsupported media type", "/auth/register", "text/plain",
			`{"display_name":"Jane Doe","email":"jane@example.com","password":"secret123"}`,
			http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE"},
		{"login malformed JSON", "/auth/login", "application/json", `{"login":`,
			http.StatusBadRequest, "BAD_REQUEST"},
		{"login unsupported media type", "/auth/login", "text/plain",
			`{"login":"jane@example.com","password":"secret123"}`,
			http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE"},
		{"login missing password", "/auth/login", "application/json", `{"login":"jane@example.com"}`,
			http.StatusUnprocessableEntity, "VALIDATION_ERROR"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			apitest.Check(t, req, rec)
			var body struct {
				Code string `json:"code"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantCode, body.Code)
		})
	}
}

func TestLoginHandler(t *testing.T) {
	srv := newServer(t)
	rec := postJSON(t, srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	rec = postJSON(t, srv, "/auth/login", `{"login":"john@example.com","password":"secret123"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body map[string]map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "john@example.com", body["user"]["email"])
	assertAuthCookies(t, rec)

	rec = postJSON(t, srv, "/auth/login", `{"login":"john@example.com","password":"wrong-password"}`)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"code":"INVALID_CREDENTIALS","message":"Invalid login or password"}`, rec.Body.String())
	assert.Empty(t, rec.Result().Cookies())
}

func TestRefreshHandler(t *testing.T) {
	srv := newServer(t)
	rec := postJSON(t, srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	oldRefresh := cookieValue(rec, auth.RefreshCookie)

	rec = postWithRefresh(t, srv, "/auth/refresh", oldRefresh)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Regexp(t, `Z$`, body["access_expires_at"])
	assertAuthCookies(t, rec)
	assert.NotEqual(t, oldRefresh, cookieValue(rec, auth.RefreshCookie))

	for name, token := range map[string]string{"rotated token": oldRefresh, "no cookie": ""} {
		rec = postWithRefresh(t, srv, "/auth/refresh", token)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, name)
		assert.JSONEq(t, `{"code":"UNAUTHORIZED","message":"Session is invalid or expired"}`, rec.Body.String(), name)
		assert.Empty(t, rec.Result().Cookies(), name)
	}
}

func TestRefreshHandlerClearsCookies(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, tx pgx.Tx)
		code  int
	}{
		{
			name: "expired",
			setup: func(t *testing.T, tx pgx.Tx) {
				_, err := tx.Exec(context.Background(), "UPDATE sessions SET expires_at = now() - interval '1 minute'")
				require.NoError(t, err)
			},
			code: http.StatusUnauthorized,
		},
		{
			name:  "banned",
			setup: ban("john@example.com"),
			code:  http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, tx := newServerTx(t)
			rec := postJSON(t, srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
			require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
			tt.setup(t, tx)

			rec = postWithRefresh(t, srv, "/auth/refresh", cookieValue(rec, auth.RefreshCookie))
			assert.Equal(t, tt.code, rec.Code)
			assertClearedCookies(t, rec)
		})
	}
}

func TestLogoutHandler(t *testing.T) {
	srv := newServer(t)
	rec := postJSON(t, srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	token := cookieValue(rec, auth.RefreshCookie)

	for _, name := range []string{"logout", "repeated logout"} {
		rec = postWithRefresh(t, srv, "/auth/logout", token)
		assert.Equal(t, http.StatusNoContent, rec.Code, name)
		assert.Empty(t, rec.Body.String(), name)
		assertClearedCookies(t, rec)
	}

	rec = postWithRefresh(t, srv, "/auth/logout", "")
	assert.Equal(t, http.StatusNoContent, rec.Code, "no cookie")
	assertClearedCookies(t, rec)

	rec = postWithRefresh(t, srv, "/auth/refresh", token)
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "session is gone")
}

func postWithRefresh(t *testing.T, h http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: auth.RefreshCookie, Value: token})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	apitest.Check(t, req, rec)
	return rec
}

func cookieValue(rec *httptest.ResponseRecorder, name string) string {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func assertClearedCookies(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	paths := map[string]string{auth.AccessCookie: "/", auth.RefreshCookie: refreshPath, auth.SessionCookie: "/"}
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, len(paths))
	for _, c := range cookies {
		assert.Empty(t, c.Value, c.Name)
		assert.Equal(t, paths[c.Name], c.Path, c.Name)
		assert.Negative(t, c.MaxAge, c.Name)
	}
}

func assertAuthCookies(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	cookies := map[string]*http.Cookie{}
	for _, c := range rec.Result().Cookies() {
		cookies[c.Name] = c
	}

	access := cookies[auth.AccessCookie]
	require.NotNil(t, access)
	assert.NotEmpty(t, access.Value)
	assert.Equal(t, "/", access.Path)

	refresh := cookies[auth.RefreshCookie]
	require.NotNil(t, refresh)
	assert.NotEmpty(t, refresh.Value)
	assert.Equal(t, refreshPath, refresh.Path)

	session := cookies[auth.SessionCookie]
	require.NotNil(t, session)
	assert.Equal(t, "1", session.Value)
	assert.Equal(t, "/", session.Path)
	assert.False(t, session.HttpOnly)
	assert.True(t, session.Expires.Equal(refresh.Expires))

	for _, c := range []*http.Cookie{access, refresh} {
		assert.True(t, c.HttpOnly, c.Name)
	}
	for _, c := range []*http.Cookie{access, refresh, session} {
		assert.True(t, c.Secure, c.Name)
		assert.Equal(t, http.SameSiteLaxMode, c.SameSite, c.Name)
		assert.False(t, c.Expires.IsZero(), c.Name)
	}
}
