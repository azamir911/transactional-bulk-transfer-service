package config

import "testing"

func TestLoadDefaultsWhenEnvVarsAreAbsent(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("HTTP_ADDR", "")

	got := Load()

	if got.DatabaseURL != defaultDatabaseURL {
		t.Fatalf("DatabaseURL=%q, want %q", got.DatabaseURL, defaultDatabaseURL)
	}
	if got.HTTPAddr != defaultHTTPAddr {
		t.Fatalf("HTTPAddr=%q, want %q", got.HTTPAddr, defaultHTTPAddr)
	}
}

func TestLoadUsesEnvOverrides(t *testing.T) {
	const databaseURL = "postgres://example:secret@db.example.com:5432/app?sslmode=require"
	const httpAddr = "127.0.0.1:9090"

	t.Setenv("DATABASE_URL", databaseURL)
	t.Setenv("HTTP_ADDR", httpAddr)

	got := Load()

	if got.DatabaseURL != databaseURL {
		t.Fatalf("DatabaseURL=%q, want %q", got.DatabaseURL, databaseURL)
	}
	if got.HTTPAddr != httpAddr {
		t.Fatalf("HTTPAddr=%q, want %q", got.HTTPAddr, httpAddr)
	}
}
