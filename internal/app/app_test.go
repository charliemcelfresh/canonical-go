package app_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/charliemcelfresh/canonical-go/internal/app"
	"github.com/charliemcelfresh/canonical-go/internal/config"
	db2 "github.com/charliemcelfresh/canonical-go/internal/db"
	"github.com/charliemcelfresh/canonical-go/internal/repository"
)

type mockServer struct {
	Handler          *http.Handler
	Started, Stopped chan struct{}
}

func (m *mockServer) ListenAndServe() error {
	return http.ErrServerClosed
}

func (m *mockServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {

}

func (m *mockServer) Shutdown(ctx context.Context) error {
	return nil
}

func (m *mockServer) Close() error {
	return nil
}

func Test_Unit_ErrServerClosed(t *testing.T) {
	c := config.New()
	db := db2.New(c)
	r := repository.New(db)
	m := &mockServer{
		Started: make(chan struct{}),
		Stopped: make(chan struct{}),
	}
	a := app.New(c, m, r, &noopLogger{})
}

type noopLogger struct {
}

func (n *noopLogger) LogAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	// do nothing
}
