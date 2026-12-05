package identity

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

type Identity struct {
	UserID uuid.UUID
	Role   string
}

type ctxKey struct{}

func With(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func From(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)
	return id, ok
}

func Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := From(r.Context()); !ok {
			httpx.WriteError(w, r, apperr.New(apperr.Unauthorized, "Authentication required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
