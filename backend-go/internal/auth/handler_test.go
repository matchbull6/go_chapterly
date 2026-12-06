package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

const refreshPath = "/api/v1/auth"

func newServer(t *testing.T) http.Handler {
	svc, _ := newService(t)
	h := auth.NewHandler(svc, auth.CookieConfig{Secure: true, RefreshPath: refreshPath})
	mux := http.NewServeMux()
	mux.Handle("POST /auth/register", httpx.HandleW(http.StatusCreated, h.Register))
	mux.Handle("POST /auth/login", httpx.HandleW(http.StatusOK, h.Login))
	mux.Handle("POST /auth/refresh", httpx.HandleW(http.StatusOK, h.Refresh))
	mux.Handle("POST /auth/logout", httpx.HandleW(http.StatusNoContent, h.Logout))
	return mux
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
			"display_name": "is required",
			"email": "must be a valid email",
			"password": "must be at least 8 characters"
		}
	}`, rec.Body.String())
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
		assertClearedCookies(t, rec)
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
	paths := map[string]string{auth.AccessCookie: "/", auth.RefreshCookie: refreshPath}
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

	for _, c := range []*http.Cookie{access, refresh} {
		assert.True(t, c.HttpOnly, c.Name)
		assert.True(t, c.Secure, c.Name)
		assert.Equal(t, http.SameSiteLaxMode, c.SameSite, c.Name)
		assert.False(t, c.Expires.IsZero(), c.Name)
	}
}
