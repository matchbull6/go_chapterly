package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

func (h *Handler) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, fromCookie := sessionToken(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}

		access, err := h.svc.Authenticate(r.Context(), token)
		switch {
		case errors.Is(err, errNoSession):
			if fromCookie {
				h.clearCookies(w)
			}
		case errors.Is(err, errUserBanned):
			if fromCookie {
				h.clearCookies(w)
			}
			httpx.WriteError(w, r, err)
			return
		case err != nil:
			httpx.WriteError(w, r, err)
			return
		default:
			if fromCookie && access.Renewed {
				h.setCookies(w, token, access.ExpiresAt)
			}
			r = r.WithContext(identity.With(r.Context(), access.Identity))
		}
		next.ServeHTTP(w, r)
	})
}

func sessionToken(r *http.Request) (string, bool) {
	if token := bearerToken(r); token != "" {
		return token, false
	}
	if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
		return c.Value, true
	}
	return "", false
}

func bearerToken(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
