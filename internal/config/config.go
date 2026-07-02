package config

import "os"

const (
	defaultDatabaseURL = "postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable"
	defaultHTTPAddr    = ":8080"
)

// Config contains runtime settings for the API server.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
}

// Load reads configuration from the environment, applying local-development defaults.
func Load() Config {
	return Config{
		DatabaseURL: envOrDefault("DATABASE_URL", defaultDatabaseURL),
		HTTPAddr:    envOrDefault("HTTP_ADDR", defaultHTTPAddr),
	}
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
