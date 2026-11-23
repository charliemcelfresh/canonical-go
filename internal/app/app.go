package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/charliemcelfresh/canonical-go/internal/config"
	"golang.org/x/sync/errgroup"
)

type Logger interface {
	LogAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr)
}

type server interface {
	ListenAndServe() error
	Shutdown(ctx context.Context) error
	Close() error
}

type app struct {
	Server server
	logger Logger
	config *config.Config
}

func New(config *config.Config, server server, logger Logger) *app {
	return &app{
		config: config,
		Server: server,
		logger: logger,
	}
}

// Serve runs the server until it fails or ctx is canceled, then shuts it
// down gracefully. It returns once the server has stopped.
func (a *app) Serve(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(
		func() error {
			if err := a.Server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	)

	g.Go(
		func() error {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), a.config.Server.ShutdownTimeout)
			defer cancel()

			if err := a.Server.Shutdown(shutdownCtx); err != nil {
				return errors.Join(
					fmt.Errorf("shutdown: %w", err),
					a.Server.Close(),
				)
			}
			return nil
		},
	)

	return g.Wait()
}
