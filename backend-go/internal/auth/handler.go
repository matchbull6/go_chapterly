package auth

import (
	"net/http"
	"time"

	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("POST /auth/register", httpx.Handle(http.StatusCreated, h.register))
}

type RegisterRequest struct {
	DisplayName string `json:"display_name" validate:"required,max=100"`
	Email       string `json:"email" validate:"required,email,max=254"`
	Password    string `json:"password" validate:"required,min=8"`
}

type AuthResponse struct {
	User UserResponse `json:"user"`
}

type UserResponse struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	Avatar      *string   `json:"avatar"`
	Bio         string    `json:"bio"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *Handler) register(r *http.Request, req RegisterRequest) (AuthResponse, error) {
	user, err := h.svc.Register(r.Context(), RegisterParams(req))
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: newUserResponse(user)}, nil
}

func newUserResponse(u db.User) UserResponse {
	return UserResponse{
		ID:          u.ID.String(),
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Email:       u.Email,
		Bio:         u.Bio,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt.UTC(),
	}
}
