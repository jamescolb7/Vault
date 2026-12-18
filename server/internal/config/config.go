package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	// Addr is the address the HTTP server listens on, e.g. ":8096".
	Addr string
	// DataDir holds the SQLite database and other persistent state.
	DataDir string
}

func Load() Config {
	return Config{
		Addr:    env("VAULT_ADDR", ":8096"),
		DataDir: env("VAULT_DATA_DIR", "data"),
	}
}

func (c Config) DatabasePath() string {
	return filepath.Join(c.DataDir, "vault.db")
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
