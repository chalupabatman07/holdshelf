package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var trustedProxies = []string{
	"127.0.0.0/8", "::1/128", // same host
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", // private LANs and Docker networks
	"fc00::/7", // IPv6 unique local
}

func New(logger *slog.Logger, apiRoutes http.Handler, ui fs.FS) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromXFF(trustedProxies...))
	r.Use(requestLogger(logger))
	r.Use(middleware.Recoverer)

	r.With(middleware.Timeout(30*time.Second)).Mount("/api", apiRoutes)

	return r
}
