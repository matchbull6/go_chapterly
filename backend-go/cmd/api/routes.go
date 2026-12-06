package main

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/health"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/identity"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

const apiPrefix = "/api/v1"

func routes(pool *pgxpool.Pool, authSvc *auth.Service, authH *auth.Handler, usersH *users.Handler) http.Handler {
	api := http.NewServeMux()
	api.Handle("POST /auth/register", httpx.HandleW(http.StatusCreated, authH.Register))
	api.Handle("POST /auth/login", httpx.HandleW(http.StatusOK, authH.Login))
	api.Handle("POST /auth/refresh", httpx.HandleW(http.StatusOK, authH.Refresh))
	api.Handle("POST /auth/logout", httpx.HandleW(http.StatusNoContent, authH.Logout))
	api.Handle("GET /users/me", identity.Require(httpx.Handle(http.StatusOK, usersH.Me)))

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler(pool))
	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, authSvc.Authenticate(api)))

	return httpx.Chain(mux, httpx.RequestID, httpx.Logger, httpx.Recover)
}
