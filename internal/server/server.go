package server

import (
	"net/http"

	"github.com/charliemcelfresh/canonical-go/internal/config"
)

func New(config *config.Config, mux http.Handler) *http.Server {
	return &http.Server{
		Handler:           mux,
		Addr:              config.Server.Addr,
		ReadHeaderTimeout: config.Server.ReadHeaderTimeout,
		MaxHeaderBytes:    config.Server.MaxHeaderBytes,
	}
}
