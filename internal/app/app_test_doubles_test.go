package app_test

import (
	"context"
	"log/slog"

	"github.com/stretchr/testify/mock"
)

type myMock struct {
	mock.Mock
}

func (m *myMock) ListenAndServe() error {
	return m.Called().Error(0)
}

func (m *myMock) Shutdown(ctx context.Context) error {
	return m.Called(ctx).Error(0)
}

func (m *myMock) Close() error {
	return m.Called().Error(0)
}

type actor struct {
	ch chan error
}

func (s *actor) block() error {
	return <-s.ch
}

func (s *actor) send(v error) {
	s.ch <- v
}

type mockServer struct {
	listen, shutdown, close actor
}

func newMockServer() *mockServer {
	return &mockServer{
		listen:   actor{ch: make(chan error, 1)},
		shutdown: actor{ch: make(chan error, 1)},
		close:    actor{ch: make(chan error, 1)},
	}
}

func (m *mockServer) ListenAndServe() error {
	return m.listen.block()
}

func (m *mockServer) Shutdown(_ context.Context) error {
	return m.shutdown.block()
}

func (m *mockServer) Close() error {
	return m.close.block()
}

type noopRepo struct{}

func (n *noopRepo) Ping(_ context.Context) error {
	return nil
}

func (n *noopRepo) Close() {}

type noopLogger struct {
}

func (n *noopLogger) LogAttrs(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	// do nothing
}
