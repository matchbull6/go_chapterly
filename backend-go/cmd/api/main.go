package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/config"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/health"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/postgres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
)

const (
	apiPrefix       = "/api/v1"
	writeTimeout    = 15 * time.Second
	shutdownTimeout = 20 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped with error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	slog.SetDefault(newLogger(cfg))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.MigrateOnStart {
		if err := postgres.Migrate(ctx, pool); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler(pool))

	authSvc, err := auth.NewService(db.New(pool), auth.Config{
		JWTSecret:    []byte(cfg.JWTSecret),
		AccessTTL:    cfg.AccessTokenTTL,
		RefreshTTL:   cfg.RefreshTokenTTL,
		PasswordCost: auth.PasswordCost,
	})
	if err != nil {
		return err
	}

	api := http.NewServeMux()
	auth.NewHandler(authSvc, auth.CookieConfig{
		Secure:      cfg.CookieSecure,
		RefreshPath: apiPrefix + "/auth",
	}).Routes(api)
	users.NewHandler(db.New(pool)).Routes(api)
	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, authSvc.Authenticate(api)))

	srv := &http.Server{
		Handler:           httpx.Chain(mux, httpx.RequestID, httpx.Logger, httpx.Recover),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return err
	}
	slog.Info("server started", "addr", ln.Addr().String(), "env", cfg.Env)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	stop()

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func newLogger(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var h slog.Handler = slog.NewTextHandler(os.Stdout, opts)
	if cfg.Env == config.EnvProd {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(httpx.LogHandler{Handler: h})
}
