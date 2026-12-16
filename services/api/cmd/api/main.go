// Command api serves the HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"agreements/api/internal/account"
	"agreements/api/internal/config"
	"agreements/api/internal/httpapi"
	"agreements/api/internal/postgres"
	"agreements/api/internal/signin"
)

func main() {
	app := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(app); err != nil {
		app.Error("api stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(app *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	provider, err := signin.Provider(cfg)
	if err != nil {
		return err
	}
	accounts, err := account.NewService(postgres.NewAccounts(pool), provider, cfg.AuthKeyID, cfg.AuthKey)
	if err != nil {
		return err
	}
	if provider == nil {
		app.Warn("sign-in is unavailable: no provider in this build")
	}

	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpapi.New(pool, accounts, httpapi.Logs{
			App: app,
			// A separate stream, so it can have its own storage and retention.
			Access: slog.New(slog.NewJSONHandler(os.Stderr, nil)),
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
		ErrorLog:          slog.NewLogLogger(slog.DiscardHandler, slog.LevelError), // can echo raw request data
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	app.Info("api starting", "addr", cfg.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		app.Info("api shut down")
		return nil
	}
}
