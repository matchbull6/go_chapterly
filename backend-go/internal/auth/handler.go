package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

const (
	SessionCookie = "session"
	FlagCookie    = "has_session"
	maxUserAgent  = 512
)

type CookieConfig struct {
	Secure bool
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

func (h *Handler) Register(w http.ResponseWriter, r *http.Request, req RegisterRequest) (AuthResponse, error) {
	sess, err := h.svc.Register(r.Context(), RegisterParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess.Token, sess.ExpiresAt)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request, req LoginRequest) (AuthResponse, error) {
	sess, err := h.svc.Login(r.Context(), LoginParams(req), clientFrom(r))
	if err != nil {
		return AuthResponse{}, err
	}
	h.setCookies(w, sess.Token, sess.ExpiresAt)
	return AuthResponse{User: users.NewResponse(sess.User)}, nil
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request, _ httpx.Empty) (httpx.Empty, error) {
	token, _ := sessionToken(r)
	h.clearCookies(w)
	return httpx.Empty{}, h.svc.Logout(r.Context(), token)
}

func (h *Handler) setCookies(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, h.cookie(SessionCookie, token, expires))
	http.SetCookie(w, h.flagCookie("1", expires))
}

func (h *Handler) clearCookies(w http.ResponseWriter) {
	for _, c := range []*http.Cookie{
		h.cookie(SessionCookie, "", time.Time{}),
		h.flagCookie("", time.Time{}),
	} {
		c.MaxAge = -1
		http.SetCookie(w, c)
	}
}

func (h *Handler) cookie(name, value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.cookies.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *Handler) flagCookie(value string, expires time.Time) *http.Cookie {
	c := h.cookie(FlagCookie, value, expires)
	c.HttpOnly = false
	return c
}

func clientFrom(r *http.Request) Client {
	token, _ := sessionToken(r)
	c := Client{UserAgent: r.UserAgent(), SessionToken: token}
	if len(c.UserAgent) > maxUserAgent {
		c.UserAgent = strings.ToValidUTF8(c.UserAgent[:maxUserAgent], "")
	}
	if ip := httpx.ClientIP(r); ip.IsValid() {
		c.IP = &ip
	}
	return c
}
