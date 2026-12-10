// Package bootstrap is the composition root: it builds every dependency,
// wires the modules together and owns the application lifecycle.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/database"
	"github.com/yasinsaee/LifeSim/backend/internal/platforms/database/mongodb"
)

var _ database.Database = (*mongodb.Client)(nil)

type App struct {
	cfg     Config
	logger  *slog.Logger
	echo    *echo.Echo
	server  *http.Server
	mongo   *mongodb.Client
	dbs     []database.Database
	indexes []mongodb.IndexSpec
}

func New(ctx context.Context, cfg Config, logger *slog.Logger) (_ *App, err error) {
	a := &App{cfg: cfg, logger: logger}

	defer func() {
		if err != nil {
			cctx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
			defer cancel()
			_ = a.Close(cctx)
		}
	}()

	a.mongo, err = mongodb.New(ctx, cfg.Mongo, mongodb.WithLogger(logger))
	if err != nil {
		return nil, fmt.Errorf("init mongodb: %w", err)
	}
	a.dbs = append(a.dbs, a.mongo)

	a.echo = newEcho(cfg.HTTP, logger)
	registerHealthRoutes(a.echo, logger, map[string]database.Pinger{"mongodb": a.mongo})

	if err = a.registerModules(ctx); err != nil {
		return nil, fmt.Errorf("register modules: %w", err)
	}
	if err = a.mongo.EnsureIndexes(ctx, a.indexes...); err != nil {
		return nil, err
	}

	a.server = newHTTPServer(cfg.HTTP, a.echo)
	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		a.logger.Info("http server listening", slog.String("addr", a.cfg.HTTP.Addr), slog.String("env", a.cfg.Env))
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
		a.logger.Info("shutdown signal received")
	case runErr = <-errCh:
		a.logger.Error("http server failed", slog.String("error", runErr.Error()))
	}

	sctx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
	defer cancel()

	shutdownErr := a.server.Shutdown(sctx)
	closeErr := a.Close(sctx)
	if shutdownErr == nil && closeErr == nil && runErr == nil {
		a.logger.Info("shutdown complete")
	}
	return errors.Join(runErr, shutdownErr, closeErr)
}

func (a *App) Close(ctx context.Context) error {
	var errs []error
	for i := len(a.dbs) - 1; i >= 0; i-- {
		if err := a.dbs[i].Close(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
