package apitest_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
)

func TestCheckResponseContract(t *testing.T) {
	const (
		user = `{"id":"01890abc-def0-7123-8123-456789abcdef","username":"jane","display_name":"Jane Doe",` +
			`"email":"jane@example.com","avatar":null,"bio":"","role":"user","created_at":"2026-12-05T10:00:00Z"}`
		refresh = `{"access_expires_at":"2026-12-05T10:15:00Z"}`
		limited = `{"code":"RATE_LIMITED","message":"Too many requests"}`
	)

	tests := []struct {
		name, method, path string
		status             int
		body, retryAfter   string
		wantFailure        string
	}{
		{name: "current_user_with_null_avatar", method: http.MethodGet, path: "/users/me", status: http.StatusOK, body: user},
		{name: "invalid_uuid", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.Replace(user, "01890abc-def0-7123-8123-456789abcdef", "invalid-id", 1), wantFailure: `/id`},
		{name: "invalid_email", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.Replace(user, "jane@example.com", "invalid-email", 1), wantFailure: `/email`},
		{name: "unexpected_user_field", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.TrimSuffix(user, "}") + `,"unexpected":true}`, wantFailure: `property "unexpected" is unsupported`},
		{name: "valid_refresh", method: http.MethodPost, path: "/auth/refresh", status: http.StatusOK, body: refresh},
		{name: "missing_refresh_expiry", method: http.MethodPost, path: "/auth/refresh", status: http.StatusOK,
			body: `{}`, wantFailure: "access_expires_at"},
		{name: "undocumented_refresh_status", method: http.MethodPost, path: "/auth/refresh", status: http.StatusCreated,
			body: refresh, wantFailure: "status is not supported"},
		{name: "unsupported_method", method: http.MethodGet, path: "/auth/refresh", status: http.StatusOK,
			body: refresh, wantFailure: "GET /auth/refresh is not described in openapi.yaml"},
		{name: "valid_retry_after", method: http.MethodPost, path: "/auth/login", status: http.StatusTooManyRequests,
			body: limited, retryAfter: "1"},
		{name: "retry_after_below_minimum", method: http.MethodPost, path: "/auth/login", status: http.StatusTooManyRequests,
			body: limited, retryAfter: "0", wantFailure: `response header "Retry-After" doesn't match schema`},
		{name: "bodyless_logout", method: http.MethodPost, path: "/auth/logout", status: http.StatusNoContent},
	}

	const childEnv = "CHAPTERLY_APITEST_EXPECT_FAILURE"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantFailure == "" || os.Getenv(childEnv) == t.Name() {
				req := httptest.NewRequest(tt.method, tt.path, nil)
				rec := httptest.NewRecorder()
				if tt.body != "" {
					rec.Header().Set("Content-Type", "application/json")
				}
				if tt.retryAfter != "" {
					rec.Header().Set("Retry-After", tt.retryAfter)
				}
				rec.WriteHeader(tt.status)
				if tt.body != "" {
					_, err := rec.WriteString(tt.body)
					require.NoError(t, err)
				}

				apitest.Check(t, req, rec)
				assert.Equal(t, tt.path, req.URL.Path)
				assert.Equal(t, tt.body, rec.Body.String())
				return
			}

			// Check reports violations directly on testing.T. Re-run just this
			// subtest in a child process so its expected failure is observable.
			exe, err := os.Executable()
			require.NoError(t, err)
			filter := "^TestCheckResponseContract$/^" + regexp.QuoteMeta(tt.name) + "$"
			cmd := exec.CommandContext(t.Context(), exe, "-test.run="+filter)
			cmd.Env = append(os.Environ(), childEnv+"="+t.Name())
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			require.ErrorAs(t, err, &exitErr, "%s", out)
			require.Equal(t, 1, exitErr.ExitCode(), "%s", out)
			assert.Contains(t, string(out), "--- FAIL: "+t.Name())
			assert.Contains(t, string(out), tt.wantFailure)
		})
	}
}
