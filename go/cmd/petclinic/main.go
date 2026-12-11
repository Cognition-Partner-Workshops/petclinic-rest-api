// Command petclinic serves the PetClinic REST API, the Go port of spring-petclinic-rest.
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

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/api"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/config"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	start := time.Now()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL, 60*time.Second)
	if err != nil {
		return err
	}
	defer pool.Close()
	if cfg.DBInit {
		if err := db.Init(ctx, pool); err != nil {
			return err
		}
	}

	handler := api.NewRouter(api.Options{
		ContextPath:     cfg.ContextPath,
		SecurityEnabled: cfg.SecurityEnabled,
		Clinic:          service.NewClinic(pool),
		Users:           service.NewUsers(pool),
		DB:              pool,
		Log:             log,
	})
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Info("started", "port", cfg.Port, "contextPath", cfg.ContextPath, "security", cfg.SecurityEnabled,
		"startupMillis", time.Since(start).Milliseconds())

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
