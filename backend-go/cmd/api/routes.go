package main

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/books"
	"github.com/matchbull6/go_chapterly/backend-go/internal/config"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/health"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

const apiPrefix = "/api/v1"

func routes(cfg config.Config, pool *pgxpool.Pool, authSvc *auth.Service, authH *auth.Handler, usersH *users.Handler, genresH *genres.Handler, booksH *books.Handler) http.Handler {
	registerLimit := httpx.NewRateLimiter(10*time.Minute, 3)
	loginLimit := httpx.NewRateLimiter(6*time.Second, 5)

	api := http.NewServeMux()
	api.Handle("POST /auth/register", registerLimit.Limit(httpx.HandleW(http.StatusCreated, authH.Register)))
	api.Handle("POST /auth/login", loginLimit.Limit(httpx.HandleW(http.StatusOK, authH.Login)))
	api.Handle("POST /auth/refresh", httpx.HandleW(http.StatusOK, authH.Refresh))
	api.Handle("POST /auth/logout", httpx.HandleW(http.StatusNoContent, authH.Logout))
	api.Handle("GET /users/me", identity.Require(httpx.Handle(http.StatusOK, usersH.Me)))
	api.Handle("GET /genres", httpx.Handle(http.StatusOK, genresH.List))
	api.Handle("GET /books", httpx.Handle(http.StatusOK, booksH.List))
	api.Handle("GET /books/{id}", httpx.Handle(http.StatusOK, booksH.Get))

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler(pool))
	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, authSvc.Authenticate(api)))

	return httpx.Chain(mux, httpx.RequestID, httpx.RealIP(cfg.TrustedProxies), httpx.Logger, httpx.Recover)
}
