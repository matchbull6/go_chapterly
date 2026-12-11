package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

const (
	AccessCookie  = "access_token"
	RefreshCookie = "refresh_token"
	SessionCookie = "has_session"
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

type RegisterRequest struct {
	DisplayName string `json:"display_name" validate:"required,max=100"`
	Email       string `json:"email" validate:"required,email,max=254"`
	Password    string `json:"password" validate:"required,min=8,max=128,nocontrol"`
}

type LoginRequest struct {
	Login    string `json:"login" validate:"required,max=254"`
	Password string `json:"password" validate:"required,max=128"`
}

type AuthResponse struct {
	User users.Response `json:"user"`
}

type RefreshResponse struct {
	AccessExpiresAt time.Time `json:"access_expires_at"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request, req RegisterRequest) (AuthResponse, error) {
	sess, err := h.svc.Register(r.Context(), RegisterParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request, req LoginRequest) (AuthResponse, error) {
	sess, err := h.svc.Login(r.Context(), LoginParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request, _ httpx.Empty) (RefreshResponse, error) {
	sess, err := h.svc.Refresh(r.Context(), refreshToken(r), clientFrom(r))
	if err != nil {
		if errors.Is(err, errSessionExpired) || errors.Is(err, errUserBanned) {
			h.clearCookies(w)
		}
		return RefreshResponse{}, err
	}
	h.setCookies(w, sess)
	return RefreshResponse{AccessExpiresAt: sess.AccessExpiresAt.UTC()}, nil
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request, _ httpx.Empty) (httpx.Empty, error) {
	h.clearCookies(w)
	return httpx.Empty{}, h.svc.Logout(r.Context(), refreshToken(r))
}

func (h *Handler) setCookies(w http.ResponseWriter, s Session) {
	http.SetCookie(w, h.cookie(AccessCookie, "/", s.AccessToken, s.AccessExpiresAt))
	http.SetCookie(w, h.cookie(RefreshCookie, h.cookies.RefreshPath, s.RefreshToken, s.RefreshExpiresAt))
	http.SetCookie(w, h.sessionCookie("1", s.RefreshExpiresAt))
}

func (h *Handler) clearCookies(w http.ResponseWriter) {
	for _, c := range []*http.Cookie{
		h.cookie(AccessCookie, "/", "", time.Time{}),
		h.cookie(RefreshCookie, h.cookies.RefreshPath, "", time.Time{}),
		h.sessionCookie("", time.Time{}),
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

func (h *Handler) sessionCookie(value string, expires time.Time) *http.Cookie {
	c := h.cookie(SessionCookie, "/", value, expires)
	c.HttpOnly = false
	return c
}

func refreshToken(r *http.Request) string {
	if c, err := r.Cookie(RefreshCookie); err == nil {
		return c.Value
	}
	return ""
}

func clientFrom(r *http.Request) Client {
	c := Client{UserAgent: r.UserAgent()}
	if len(c.UserAgent) > maxUserAgent {
		c.UserAgent = strings.ToValidUTF8(c.UserAgent[:maxUserAgent], "")
	}
	if ip := httpx.ClientIP(r); ip.IsValid() {
		c.IP = &ip
	}
	return c
}
