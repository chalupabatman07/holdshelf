package config

import (
	"fmt"
	"log/slog"
	"os"
)

type Config struct {
	Port     string     // HOLDSHELF_PORT, default "8080"
	DataDir  string     // HOLDSHELF_DATA_DIR, default "./data" ("/config" in Docker)
	LogLevel slog.Level // HOLDSHELF_LOG_LEVEL: debug, info, warn, error; default info
}

func Load() (Config, error) {
	cfg := Config{
		Port:    getenv("HOLDSHELF_PORT", "8080"),
		DataDir: getenv("HOLDSHELF_DATA_DIR", "./data"),
	}

	levelText := getenv("HOLDSHELF_LOG_LEVEL", "info")
	if err := cfg.LogLevel.UnmarshalText([]byte(levelText)); err != nil {
		return Config{}, fmt.Errorf("HOLDSHELF_LOG_LEVEL: %w", err)
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
