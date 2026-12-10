// Package config reads the server's settings from environment variables.
// Under systemd these come from the EnvironmentFile named in the unit.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	// Addr is the address the HTTP server listens on.
	Addr string
	// DBPath is the SQLite database file.
	DBPath string
	// FrontendDir, if set, is served at "/" so one process hosts the whole site.
	FrontendDir string
	// TrustProxy makes the server take the client IP from X-Forwarded-For.
	// Turn it on only when a reverse proxy (nginx, Caddy) sits in front.
	TrustProxy bool
	// SignupsPerMinute is how many sign-up requests one IP may send per minute.
	SignupsPerMinute int
}

func Load() (Config, error) {
	cfg := Config{
		Addr:             getenv("RULDA_ADDR", "127.0.0.1:8080"),
		DBPath:           getenv("RULDA_DB_PATH", "rulda.db"),
		FrontendDir:      os.Getenv("RULDA_FRONTEND_DIR"),
		SignupsPerMinute: 5,
	}

	if v := os.Getenv("RULDA_TRUST_PROXY"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("RULDA_TRUST_PROXY: %w", err)
		}
		cfg.TrustProxy = b
	}

	if v := os.Getenv("RULDA_SIGNUPS_PER_MINUTE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("RULDA_SIGNUPS_PER_MINUTE must be a positive integer, got %q", v)
		}
		cfg.SignupsPerMinute = n
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
