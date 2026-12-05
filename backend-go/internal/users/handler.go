package users

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

type Response struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	Avatar      *string   `json:"avatar"`
	Bio         string    `json:"bio"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewResponse(u db.User) Response {
	return Response{
		ID:          u.ID.String(),
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Email:       u.Email,
		Bio:         u.Bio,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt.UTC(),
	}
}

type Handler struct {
	q *db.Queries
}

func NewHandler(q *db.Queries) *Handler {
	return &Handler{q: q}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /users/me", identity.Require(httpx.Handle(http.StatusOK, h.me)))
}

func (h *Handler) me(r *http.Request, _ httpx.Empty) (Response, error) {
	id, _ := identity.From(r.Context())
	user, err := h.q.GetUserByID(r.Context(), id.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Response{}, apperr.New(apperr.Unauthorized, "Authentication required")
	}
	if err != nil {
		return Response{}, fmt.Errorf("get user: %w", err)
	}
	return NewResponse(user), nil
}
