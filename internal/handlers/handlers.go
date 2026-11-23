package handlers

import (
	"context"
	"net/http"
	"slices"
)

type repo interface {
	Ping(ctx context.Context) error
	Close()
}

type handler struct {
	Repo    repo
	Handler http.Handler
}

func Chain(h http.HandlerFunc, mws ...func(http.Handler) http.Handler) http.HandlerFunc {
	var next http.Handler = h
	for _, mw := range slices.Backward(mws) {
		next = mw(next)
	}
	return next.ServeHTTP
}

func New(repo repo) *handler {
	h := &handler{Repo: repo}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", Chain(h.Hello, JSONResponse))
	mux.HandleFunc("GET /health", Chain(h.Health, JSONResponse))

	h.Handler = mux
	return h
}
