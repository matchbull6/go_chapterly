package auth

import (
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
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
	mux.Handle("POST /auth/refresh", httpx.HandleW(http.StatusOK, h.refresh))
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
	User users.Response `json:"user"`
}

type RefreshResponse struct {
	AccessExpiresAt time.Time `json:"access_expires_at"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request, req RegisterRequest) (AuthResponse, error) {
	sess, err := h.svc.Register(r.Context(), RegisterParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request, req LoginRequest) (AuthResponse, error) {
	sess, err := h.svc.Login(r.Context(), LoginParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request, _ httpx.Empty) (RefreshResponse, error) {
	var token string
	if c, err := r.Cookie(RefreshCookie); err == nil {
		token = c.Value
	}

	sess, err := h.svc.Refresh(r.Context(), token, clientFrom(r))
	if err != nil {
		if errors.As(err, new(*apperr.Error)) {
			h.clearCookies(w)
		}
		return RefreshResponse{}, err
	}
	h.setCookies(w, sess)
	return RefreshResponse{AccessExpiresAt: sess.AccessExpiresAt.UTC()}, nil
}

func (h *Handler) setCookies(w http.ResponseWriter, s Session) {
	http.SetCookie(w, h.cookie(AccessCookie, "/", s.AccessToken, s.AccessExpiresAt))
	http.SetCookie(w, h.cookie(RefreshCookie, h.cookies.RefreshPath, s.RefreshToken, s.RefreshExpiresAt))
}

func (h *Handler) clearCookies(w http.ResponseWriter) {
	for _, c := range []*http.Cookie{
		h.cookie(AccessCookie, "/", "", time.Time{}),
		h.cookie(RefreshCookie, h.cookies.RefreshPath, "", time.Time{}),
	} {
		c.MaxAge = -1
		http.SetCookie(w, c)
	}
}

func (h *Handler) cookie(name, path, value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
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
