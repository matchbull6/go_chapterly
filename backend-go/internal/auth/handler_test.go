package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
)

func newServer(t *testing.T) http.Handler {
	mux := http.NewServeMux()
	auth.NewHandler(newService(t)).Routes(mux)
	return mux
}

func postJSON(h http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRegisterHandler(t *testing.T) {
	srv := newServer(t)

	rec := postJSON(srv, "/auth/register", `{"display_name":"John Doe","email":"john@example.com","password":"secret123"}`)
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

	rec = postJSON(srv, "/auth/register", `{"display_name":"Other","email":"JOHN@example.com","password":"secret123"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.JSONEq(t, `{"code":"CONFLICT","message":"Email is taken"}`, rec.Body.String())
}

func TestRegisterHandlerValidation(t *testing.T) {
	rec := postJSON(newServer(t), "/auth/register", `{"display_name":"","email":"nope","password":"123"}`)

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
