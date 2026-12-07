package app_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/charliemcelfresh/canonical-go/internal/app"
	"github.com/charliemcelfresh/canonical-go/internal/config"
	"github.com/stretchr/testify/mock"
)

func Test_Unit_ListenAndServeErrorShutdownFailedCloseFailed(t *testing.T) {
	srv := new(myMock)
	srv.On("ListenAndServe").Return(nil)
	shutdownErr := errors.New("shutdown failed")
	srv.On("Shutdown", mock.Anything).Return(shutdownErr)
	closedErr := errors.New("closed failed")
	srv.On("Close").Return(closedErr)
	a := app.New(config.New(), srv, &noopLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- a.Serve(ctx) }()

	cancel()
	err := <-errCh

	if !errors.Is(err, shutdownErr) {
		t.Fatalf("got %v", err)
	}
	if !errors.Is(err, closedErr) {
		t.Fatalf("got %v", err)
	}
}

func Test_Unit_ListenAndServeErrorNotErrServerClosed(t *testing.T) {
	srv := new(myMock)
	listenAndServeErr := errors.New("Other ListenAndServe Err")
	srv.On("ListenAndServe").Return(listenAndServeErr)
	srv.On("Shutdown", mock.Anything).Return(nil)
	srv.On("Close").Return(nil)
	a := app.New(config.New(), srv, &noopLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- a.Serve(ctx) }()

	cancel()
	err := <-errCh

	if !errors.Is(err, listenAndServeErr) {
		t.Fatalf("got %v", err)
	}
}

func Test_Unit_ListenAndServeErrorShutdownFailedCloseSucceeded(t *testing.T) {
	srv := new(myMock)
	srv.On("ListenAndServe").Return(http.ErrServerClosed)
	shutdownFailedErr := errors.New("Shutdown failed")
	srv.On("Shutdown", mock.Anything).Return(shutdownFailedErr)
	srv.On("Close").Return(nil)
	a := app.New(config.New(), srv, &noopLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- a.Serve(ctx) }()

	cancel()
	err := <-errCh

	if !errors.Is(err, shutdownFailedErr) {
		t.Fatalf("got %v", err)
	}
}
