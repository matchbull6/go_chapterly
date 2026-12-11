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

func routes(cfg config.Config, pool *pgxpool.Pool, authH *auth.Handler, usersH *users.Handler, genresH *genres.Handler, booksH *books.Handler) http.Handler {
	registerLimit := httpx.NewRateLimiter(10*time.Minute, 3)
	loginLimit := httpx.NewRateLimiter(6*time.Second, 5)

	api := http.NewServeMux()
	api.Handle("GET /users/me", identity.Require(httpx.Handle(http.StatusOK, usersH.Me)))
	api.Handle("GET /genres", httpx.Handle(http.StatusOK, genresH.List))
	api.Handle("GET /books", httpx.Handle(http.StatusOK, booksH.List))
	api.Handle("GET /books/{id}", httpx.Handle(http.StatusOK, booksH.Get))

	authMux := http.NewServeMux()
	authMux.Handle("POST /auth/register", registerLimit.Limit(httpx.HandleW(http.StatusCreated, authH.Register)))
	authMux.Handle("POST /auth/login", loginLimit.Limit(httpx.HandleW(http.StatusOK, authH.Login)))
	authMux.Handle("POST /auth/logout", httpx.HandleW(http.StatusNoContent, authH.Logout))

	root := http.NewServeMux()
	root.Handle("/auth/", authMux)
	root.Handle("/", authH.Authenticate(api))

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler(pool))
	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, root))

	return httpx.Chain(mux, httpx.RequestID, httpx.RealIP(cfg.TrustedProxies), httpx.Logger, httpx.Recover)
}
