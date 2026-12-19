package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/chalupabatman07/holdshelf/internal/config"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "holdshelf:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	logger.Info("listening", "port", cfg.Port, "version", version)

	return http.ListenAndServe(":"+cfg.Port, http.NotFoundHandler())
}
