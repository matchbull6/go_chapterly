package auth

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

const (
	AccessCookie  = "access_token"
	RefreshCookie = "refresh_token"
	maxUserAgent  = 512
)

type CookieConfig struct {
	Secure      bool
	RefreshPath string
}

type Handler struct {
	svc     *Service
	cookies CookieConfig
}

func NewHandler(svc *Service, cookies CookieConfig) *Handler {
	return &Handler{svc: svc, cookies: cookies}
}

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("POST /auth/register", httpx.HandleW(http.StatusCreated, h.register))
	mux.Handle("POST /auth/login", httpx.HandleW(http.StatusOK, h.login))
}

type RegisterRequest struct {
	DisplayName string `json:"display_name" validate:"required,max=100"`
	Email       string `json:"email" validate:"required,email,max=254"`
	Password    string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Login    string `json:"login" validate:"required,max=254"`
	Password string `json:"password" validate:"required"`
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

func (h *Handler) register(w http.ResponseWriter, r *http.Request, req RegisterRequest) (AuthResponse, error) {
	sess, err := h.svc.Register(r.Context(), RegisterParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: newUserResponse(sess.User)}, nil
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request, req LoginRequest) (AuthResponse, error) {
	sess, err := h.svc.Login(r.Context(), LoginParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: newUserResponse(sess.User)}, nil
}

func (h *Handler) setCookies(w http.ResponseWriter, s Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessCookie,
		Value:    s.AccessToken,
		Path:     "/",
		Expires:  s.AccessExpiresAt,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookie,
		Value:    s.RefreshToken,
		Path:     h.cookies.RefreshPath,
		Expires:  s.RefreshExpiresAt,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clientFrom(r *http.Request) Client {
	c := Client{UserAgent: r.UserAgent()}
	if len(c.UserAgent) > maxUserAgent {
		c.UserAgent = strings.ToValidUTF8(c.UserAgent[:maxUserAgent], "")
	}
	if addr, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		ip := addr.Addr().Unmap()
		c.IP = &ip
	}
	return c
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
