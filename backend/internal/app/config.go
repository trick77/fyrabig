// Package app holds the configuration and wires the router and middleware stack.
package app

import (
	"github.com/trick77/ship/kit/env"
	"github.com/trick77/ship/kit/logging"
)

// Config is the runtime configuration, all of it BACKEND_* variables (.env.example).
type Config struct {
	// Addr is the listen address; the -healthcheck probe dials it too.
	Addr string
	// DataDir is the writable directory: the database.
	DataDir string
	// LogLevel is debug, info, warn or error.
	LogLevel string
}

// LoadConfig reads the configuration through lookup (os.Getenv) and reports every fault at once.
func LoadConfig(lookup func(string) string) (Config, error) {
	r := env.New(lookup)
	cfg := Config{
		Addr:     r.String("BACKEND_ADDR", ":8080"),
		DataDir:  r.String("BACKEND_DATA_DIR", "data"),
		LogLevel: r.String("BACKEND_LOG_LEVEL", "info"),
	}
	if _, err := logging.ParseLevel(cfg.LogLevel); err != nil {
		r.Fail("BACKEND_LOG_LEVEL: %v", err)
	}
	return cfg, r.Err()
}
