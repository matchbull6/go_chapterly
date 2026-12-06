package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
)

func (s *Service) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok, err := s.identify(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if ok {
			r = r.WithContext(identity.With(r.Context(), id))
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) identify(r *http.Request) (identity.Identity, bool, error) {
	token := bearerToken(r)
	if token == "" {
		if c, err := r.Cookie(AccessCookie); err == nil {
			token = c.Value
		}
	}
	if token == "" {
		return identity.Identity{}, false, nil
	}

	userID, err := s.ParseAccessToken(token)
	if err != nil {
		return identity.Identity{}, false, nil
	}

	access, err := s.q.GetUserAccess(r.Context(), userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Identity{}, false, nil
	}
	if err != nil {
		return identity.Identity{}, false, fmt.Errorf("get user access: %w", err)
	}
	if access.IsBanned {
		return identity.Identity{}, false, nil
	}
	return identity.Identity{UserID: userID, Role: access.Role}, true, nil
}

func bearerToken(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
