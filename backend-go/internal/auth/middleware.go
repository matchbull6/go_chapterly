package auth

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

func (s *Service) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := s.identify(r); ok {
			r = r.WithContext(identity.With(r.Context(), id))
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) identify(r *http.Request) (identity.Identity, bool) {
	token := bearerToken(r)
	if token == "" {
		if c, err := r.Cookie(AccessCookie); err == nil {
			token = c.Value
		}
	}
	if token == "" {
		return identity.Identity{}, false
	}

	claims, err := s.ParseAccessToken(token)
	if err != nil {
		return identity.Identity{}, false
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return identity.Identity{}, false
	}
	return identity.Identity{UserID: userID, Role: claims.Role}, true
}

func bearerToken(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
