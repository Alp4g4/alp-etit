package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	usecaseauth "github.com/Alp4g4/alp-etit/internal/application/usecases/auth"
	"github.com/Alp4g4/alp-etit/internal/delivery/web"
	"github.com/Alp4g4/alp-etit/internal/infrastructure/googleoauth"
	"github.com/Alp4g4/alp-etit/internal/infrastructure/postgres"
	"github.com/Alp4g4/alp-etit/internal/infrastructure/system"
)

const shutdownTimeout = 10 * time.Second

type UseCases struct {
	StartOAuthLogin    *usecaseauth.StartOAuthLoginUC
	CompleteOAuthLogin *usecaseauth.CompleteOAuthLoginUC
	GetSessionUser     *usecaseauth.GetSessionUserUC
}

type App struct {
	cfg        Config
	useCases   UseCases
	pool       *pgxpool.Pool
	httpServer *http.Server
}

func NewApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	authStore := postgres.AuthStore{
		UserStore:    postgres.NewUserStore(pool),
		SessionStore: postgres.NewSessionStore(pool),
	}

	oauthClient, err := googleoauth.NewClient(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("building google oauth client: %w", err)
	}

	clk := system.NewClock()

	useCases := UseCases{
		StartOAuthLogin:    usecaseauth.NewStartOAuthLoginUC(oauthClient),
		CompleteOAuthLogin: usecaseauth.NewCompleteOAuthLoginUC(oauthClient, authStore, clk, cfg.AllowedEmails),
		GetSessionUser:     usecaseauth.NewGetSessionUserUC(authStore, clk),
	}

	logger := newLogger(cfg)
	authHandler := web.NewAuthHandler(useCases.StartOAuthLogin, useCases.CompleteOAuthLogin, cfg.CookieSecure, logger)
	homeHandler := web.NewHomeHandler()
	router := web.NewRouter(authHandler, homeHandler, useCases.GetSessionUser, logger)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: router}

	return &App{cfg: cfg, useCases: useCases, pool: pool, httpServer: server}, nil
}

func newLogger(cfg Config) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		fmt.Fprintf(os.Stderr, "listening on %s\n", a.httpServer.Addr)
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return a.httpServer.Shutdown(shutdownCtx)
}

func (a *App) Close() {
	a.pool.Close()
}
