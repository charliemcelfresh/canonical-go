package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/charliemcelfresh/canonical-go/internal/app"
	"github.com/charliemcelfresh/canonical-go/internal/config"
	"github.com/charliemcelfresh/canonical-go/internal/db"
	"github.com/charliemcelfresh/canonical-go/internal/handlers"
	"github.com/charliemcelfresh/canonical-go/internal/repository"
	"github.com/charliemcelfresh/canonical-go/internal/server"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env only when APP_ENV is unset (local development).
	// Note that .env is not checked in, so that we'll exit if
	// APP_ENV is not set in any other environment.
	if os.Getenv("APP_ENV") == "" {
		if err := godotenv.Load(); err != nil {
			log.Fatalf("godotenv.Load failure: %v", err)
		}
	}

	// First signal cancels ctx; second signal forces process exit.
	ctx, stop := withGracefulSignaling(context.Background(), os.Exit)
	defer stop()

	err := func() error {
		c := config.New()
		myLogger := slog.New(
			slog.NewJSONHandler(
				os.Stdout, &slog.HandlerOptions{
					Level: c.Logger.Level,
				},
			),
		)
		repo := repository.New(db.New(c))
		// Always close the pool, whether Serve returns an error or not.
		defer repo.Close()
		myHandler := handlers.New(repo)
		myServer := server.New(c, myHandler.Handler)
		myApp := app.New(c, myServer, myLogger)
		return myApp.Serve(ctx)
	}()

	// Any error from the composition root is fatal.
	if err != nil {
		log.Fatalf("exiting main: %v", err)
	}
}

// withGracefulSignaling returns a context that is canceled on the first
// SIGINT/SIGTERM. A second signal forces an immediate exit via the supplied
// exit function. The returned stop function should be deferred to release
// the signal listener.
func withGracefulSignaling(ctx context.Context, exit func(int)) (context.Context, func()) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	go func() {
		// Wait for the first signal (or any other cancellation).
		<-ctx.Done()
		// Restore default signal behavior so a second signal can terminate us.
		stop()
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		// Block until the second signal arrives.
		<-sig
		exit(1)
	}()
	return ctx, stop
}
