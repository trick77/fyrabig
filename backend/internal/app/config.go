// Package app holds the configuration and wires the router and middleware stack.
package app

import (
	"github.com/trick77/ship/kit/env"
	"github.com/trick77/ship/kit/logging"
)

// Config is the runtime configuration, all of it BACKEND_* variables (.env.example).
type Config struct {
	// Addr is the listen address; the -healthcheck probe dials it too. Loopback unless set: the server speaks plain
	// HTTP, and passwords must not cross a network that way. The image sets :8080, and compose.yaml publishes that
	// on loopback, for a reverse proxy with TLS to stand in front of.
	Addr string
	// Hosts are the names the server may be called by, besides the loopback ones (Build).
	Hosts []string
	// DataDir is the writable directory: the database and the key the session cookies are signed with.
	DataDir string
	// Registration says anyone who reaches the server may open an account. Closed, only who has one gets in.
	Registration bool
	// TrustedProxies is the number of reverse proxies in front of the server: a caller's address, which sign-in
	// attempts are spaced by, is read that many entries from the right of X-Forwarded-For. 0 takes the peer's.
	TrustedProxies int
	// LogLevel is debug, info, warn or error.
	LogLevel string
}

// LoadConfig reads the configuration through lookup (os.Getenv) and reports every fault at once.
func LoadConfig(lookup func(string) string) (Config, error) {
	r := env.New(lookup)
	cfg := Config{
		Addr:     r.String("BACKEND_ADDR", "127.0.0.1:8080"),
		Hosts:    r.List("BACKEND_HOSTS", nil),
		DataDir:  r.String("BACKEND_DATA_DIR", "data"),
		LogLevel: r.String("BACKEND_LOG_LEVEL", "info"),

		Registration:   r.Enum("BACKEND_REGISTRATION", "open", "open", "closed") == "open",
		TrustedProxies: r.Int("BACKEND_TRUSTED_PROXIES", 0),
	}
	if cfg.TrustedProxies < 0 {
		r.Fail("BACKEND_TRUSTED_PROXIES: %d, want 0 or more", cfg.TrustedProxies)
	}
	if _, err := logging.ParseLevel(cfg.LogLevel); err != nil {
		r.Fail("BACKEND_LOG_LEVEL: %v", err)
	}
	return cfg, r.Err()
}
