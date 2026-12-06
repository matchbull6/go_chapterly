package users_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

func TestMe(t *testing.T) {
	q := db.New(testdb.Tx(t))
	user, err := q.CreateUser(context.Background(), db.CreateUserParams{
		Username:    "jane",
		DisplayName: "Jane Doe",
		Email:       "jane@example.com",
	})
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle("GET /users/me", identity.Require(httpx.Handle(http.StatusOK, users.NewHandler(q).Me)))

	get := func(id *identity.Identity) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		if id != nil {
			req = req.WithContext(identity.With(req.Context(), *id))
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		apitest.Check(t, req, rec)
		return rec
	}

	rec := get(&identity.Identity{UserID: user.ID, Role: user.Role})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{
		"id": "`+user.ID.String()+`",
		"username": "jane",
		"display_name": "Jane Doe",
		"email": "jane@example.com",
		"avatar": null,
		"bio": "",
		"role": "user",
		"created_at": "`+user.CreatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00")+`"
	}`, rec.Body.String())

	rec = get(nil)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	rec = get(&identity.Identity{UserID: uuid.New(), Role: "user"})
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"code":"UNAUTHORIZED","message":"Authentication required"}`, rec.Body.String())
}
