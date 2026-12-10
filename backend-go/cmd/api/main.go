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
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/books"
	"github.com/matchbull6/go_chapterly/backend-go/internal/config"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/postgres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/users"
	"github.com/matchbull6/go_chapterly/backend-go/internal/worker"
)

const (
	writeTimeout           = 15 * time.Second
	shutdownTimeout        = 20 * time.Second
	sessionCleanupInterval = time.Hour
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
	if cfg.Env == config.EnvProd && len(cfg.TrustedProxies) == 0 {
		slog.Warn("TRUSTED_PROXIES is empty: behind a reverse proxy all clients share the proxy IP in rate limits and sessions")
	}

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

	authSvc, err := auth.NewService(pool, auth.Config{
		JWTSecret:  []byte(cfg.JWTSecret),
		AccessTTL:  cfg.AccessTokenTTL,
		RefreshTTL: cfg.RefreshTokenTTL,
		Password:   auth.DefaultPasswordParams,
	})
	if err != nil {
		return err
	}

	authH := auth.NewHandler(authSvc, auth.CookieConfig{
		Secure:      cfg.CookieSecure,
		RefreshPath: apiPrefix + "/auth",
	})
	usersH := users.NewHandler(db.New(pool))
	genresH := genres.NewHandler(db.New(pool))
	booksH := books.NewHandler(db.New(pool))

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer cancelWorkers()
	workers.Go(func() {
		worker.Every(workerCtx, "delete expired sessions", sessionCleanupInterval, authSvc.DeleteExpiredSessions)
	})

	srv := &http.Server{
		Handler:           routes(cfg, pool, authSvc, authH, usersH, genresH, booksH),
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
	var h slog.Handler
	if cfg.Env == config.EnvProd {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})
	} else {
		h = httpx.NewDevHandler(os.Stdout, cfg.LogLevel, isTerminal(os.Stdout))
	}
	return slog.New(httpx.LogHandler{Handler: h})
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
