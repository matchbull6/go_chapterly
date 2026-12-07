package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
)

type createReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type createResp struct {
	ID string `json:"id"`
}

func TestHandle(t *testing.T) {
	ok := func(_ *http.Request, req createReq) (createResp, error) {
		return createResp{ID: "1"}, nil
	}

	tests := []struct {
		name        string
		contentType string
		body        string
		fn          Func[createReq, createResp]
		wantCode    int
		wantBody    string
	}{
		{
			name:     "created",
			body:     `{"email":"a@b.co","password":"12345678"}`,
			fn:       ok,
			wantCode: http.StatusCreated,
			wantBody: `{"id":"1"}`,
		},
		{
			name:        "content type with charset",
			contentType: "application/json; charset=utf-8",
			body:        `{"email":"a@b.co","password":"12345678"}`,
			fn:          ok,
			wantCode:    http.StatusCreated,
			wantBody:    `{"id":"1"}`,
		},
		{
			name:        "wrong content type",
			contentType: "text/plain",
			body:        `{}`,
			fn:          ok,
			wantCode:    http.StatusUnsupportedMediaType,
			wantBody:    `{"code":"UNSUPPORTED_MEDIA_TYPE","message":"Content-Type must be application/json"}`,
		},
		{
			name:     "invalid json",
			body:     `{"email":`,
			fn:       ok,
			wantCode: http.StatusBadRequest,
			wantBody: `{"code":"BAD_REQUEST","message":"Invalid JSON"}`,
		},
		{
			name:     "empty body",
			body:     ``,
			fn:       ok,
			wantCode: http.StatusBadRequest,
			wantBody: `{"code":"BAD_REQUEST","message":"Body is empty"}`,
		},
		{
			name:     "unknown field",
			body:     `{"email":"a@b.co","password":"12345678","role":"admin"}`,
			fn:       ok,
			wantCode: http.StatusBadRequest,
			wantBody: `{"code":"BAD_REQUEST","message":"Unknown field \"role\""}`,
		},
		{
			name:     "wrong type",
			body:     `{"email":1,"password":"12345678"}`,
			fn:       ok,
			wantCode: http.StatusBadRequest,
			wantBody: `{"code":"BAD_REQUEST","message":"Field email has wrong type"}`,
		},
		{
			name:     "two objects",
			body:     `{"email":"a@b.co","password":"12345678"}{}`,
			fn:       ok,
			wantCode: http.StatusBadRequest,
			wantBody: `{"code":"BAD_REQUEST","message":"Body must contain a single JSON object"}`,
		},
		{
			name:     "validation",
			body:     `{"email":"nope","password":"123"}`,
			fn:       ok,
			wantCode: http.StatusUnprocessableEntity,
			wantBody: `{"code":"VALIDATION_ERROR","message":"Validation failed","fields":{"email":{"code":"invalid_email"},"password":{"code":"too_short","params":{"min":8}}}}`,
		},
		{
			name: "app error",
			body: `{"email":"a@b.co","password":"12345678"}`,
			fn: func(*http.Request, createReq) (createResp, error) {
				return createResp{}, apperr.New(apperr.Conflict, "Email is taken")
			},
			wantCode: http.StatusConflict,
			wantBody: `{"code":"CONFLICT","message":"Email is taken"}`,
		},
		{
			name: "internal error is hidden",
			body: `{"email":"a@b.co","password":"12345678"}`,
			fn: func(*http.Request, createReq) (createResp, error) {
				return createResp{}, errors.New("db is on fire")
			},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"code":"INTERNAL_ERROR","message":"Internal server error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			contentType := tt.contentType
			if contentType == "" {
				contentType = "application/json"
			}
			req.Header.Set("Content-Type", contentType)

			rec := httptest.NewRecorder()
			Handle(http.StatusCreated, tt.fn).ServeHTTP(rec, req)

			require.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tt.wantBody, rec.Body.String())
		})
	}
}

func TestHandleEmptyRequest(t *testing.T) {
	h := Handle(http.StatusOK, func(r *http.Request, _ Empty) (createResp, error) {
		return createResp{ID: r.PathValue("id")}, nil
	})
	mux := http.NewServeMux()
	mux.Handle("GET /items/{id}", h)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/42", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"id":"42"}`, rec.Body.String())
}

func TestHandleW(t *testing.T) {
	h := HandleW(http.StatusOK, func(w http.ResponseWriter, _ *http.Request, _ Empty) (createResp, error) {
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc"})
		return createResp{ID: "1"}, nil
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "session=abc", rec.Header().Get("Set-Cookie"))
	assert.JSONEq(t, `{"id":"1"}`, rec.Body.String())
}

func TestHandleNoContent(t *testing.T) {
	h := Handle(http.StatusNoContent, func(*http.Request, Empty) (Empty, error) {
		return Empty{}, nil
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/", nil))

	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
}
