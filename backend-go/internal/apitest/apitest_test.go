package apitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	const (
		user = `{"id":"01890abc-def0-7123-8123-456789abcdef","username":"jane","display_name":"Jane Doe",` +
			`"email":"jane@example.com","avatar":null,"bio":"","role":"user","created_at":"2026-12-05T10:00:00Z"}`
		refresh = `{"access_expires_at":"2026-12-05T10:15:00Z"}`
		limited = `{"code":"RATE_LIMITED","message":"Too many requests"}`
		cookie  = "access_token=x; Path=/; HttpOnly"
	)

	tests := []struct {
		name, method, path          string
		status                      int
		body, retryAfter, setCookie string
		wantErr                     string
	}{
		{name: "user with null avatar", method: http.MethodGet, path: "/users/me", status: http.StatusOK, body: user},
		{name: "invalid uuid", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.Replace(user, "01890abc-def0-7123-8123-456789abcdef", "invalid-id", 1), wantErr: `"/id"`},
		{name: "invalid email", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.Replace(user, "jane@example.com", "invalid-email", 1), wantErr: `"/email"`},
		{name: "unexpected field", method: http.MethodGet, path: "/users/me", status: http.StatusOK,
			body: strings.TrimSuffix(user, "}") + `,"unexpected":true}`, wantErr: `property "unexpected" is unsupported`},
		{name: "refresh", method: http.MethodPost, path: "/auth/refresh", status: http.StatusOK, body: refresh, setCookie: cookie},
		{name: "missing set-cookie", method: http.MethodPost, path: "/auth/refresh", status: http.StatusOK,
			body: refresh, wantErr: `response header "Set-Cookie" missing`},
		{name: "missing refresh expiry", method: http.MethodPost, path: "/auth/refresh", status: http.StatusOK,
			body: `{}`, setCookie: cookie, wantErr: "access_expires_at"},
		{name: "undocumented status", method: http.MethodPost, path: "/auth/refresh", status: http.StatusCreated,
			body: refresh, wantErr: "status is not supported"},
		{name: "undocumented method", method: http.MethodGet, path: "/auth/refresh", status: http.StatusOK,
			body: refresh, wantErr: "not described in openapi.yaml"},
		{name: "retry after", method: http.MethodPost, path: "/auth/login", status: http.StatusTooManyRequests,
			body: limited, retryAfter: "1"},
		{name: "retry after below minimum", method: http.MethodPost, path: "/auth/login", status: http.StatusTooManyRequests,
			body: limited, retryAfter: "0", wantErr: `response header "Retry-After" doesn't match schema`},
		{name: "missing retry after", method: http.MethodPost, path: "/auth/login", status: http.StatusTooManyRequests,
			body: limited, wantErr: `response header "Retry-After" missing`},
		{name: "logout without body", method: http.MethodPost, path: "/auth/logout", status: http.StatusNoContent, setCookie: cookie},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			if tt.body != "" {
				rec.Header().Set("Content-Type", "application/json")
			}
			if tt.retryAfter != "" {
				rec.Header().Set("Retry-After", tt.retryAfter)
			}
			if tt.setCookie != "" {
				rec.Header().Add("Set-Cookie", tt.setCookie)
			}
			rec.WriteHeader(tt.status)
			if tt.body != "" {
				_, err := rec.WriteString(tt.body)
				require.NoError(t, err)
			}

			err := validate(req, rec)
			assert.Equal(t, tt.path, req.URL.Path, "request is not modified")
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestSchemasAreClosed(t *testing.T) {
	doc, err := loadDoc()
	require.NoError(t, err)
	require.NotEmpty(t, doc.Components.Schemas)

	var check func(path string, ref *openapi3.SchemaRef)
	check = func(path string, ref *openapi3.SchemaRef) {
		if ref == nil || ref.Value == nil || ref.Ref != "" {
			return
		}
		s := ref.Value
		if len(s.Properties) > 0 {
			has := s.AdditionalProperties.Has
			assert.True(t, has != nil && !*has, "%s: object with properties must set additionalProperties: false", path)
		}
		for name, prop := range s.Properties {
			check(path+"."+name, prop)
		}
		check(path+"[]", s.Items)
		check(path+"{}", s.AdditionalProperties.Schema)
	}
	for name, ref := range doc.Components.Schemas {
		check(name, &openapi3.SchemaRef{Value: ref.Value})
	}
}
