// Command server runs the app: sign-in, the profile API and the UI.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/trick77/ship/kit/httpx"
	"github.com/trick77/ship/kit/logging"
	"github.com/trick77/ship/kit/run"

	"github.com/trick77/fyrabig/backend/internal/account"
	"github.com/trick77/fyrabig/backend/internal/app"
	"github.com/trick77/fyrabig/backend/internal/profile"
	"github.com/trick77/fyrabig/backend/internal/store"
	"github.com/trick77/fyrabig/backend/web"
)

// httpDrain is how long in-flight requests get on shutdown.
const httpDrain = 10 * time.Second

// The container healthcheck: distroless has no wget.
var healthcheckFlag = flag.Bool("healthcheck", false, "probe the local /readyz and exit 0 (ready) or 1 (not)")

func main() {
	flag.Parse()
	// Before the configuration is read, at the default level: a bad one is reported in the same format.
	if err := setupLog(""); err != nil {
		slog.Error("logging setup", logging.Err(err))
		os.Exit(1)
	}
	cfg, err := app.LoadConfig(os.Getenv)
	if err != nil {
		slog.Error("config", logging.Err(err))
		os.Exit(1)
	}
	if *healthcheckFlag {
		os.Exit(httpx.Healthcheck(httpx.LocalURL(cfg.Addr, "/readyz")))
	}
	if err := serve(cfg); err != nil {
		slog.Error("fatal", logging.Err(err))
		os.Exit(1)
	}
	slog.Info("stopped")
}

func setupLog(level string) error {
	_, err := logging.Setup(logging.Options{Level: level, LevelVar: "BACKEND_LOG_LEVEL",
		Format: logging.ECS, Service: "fyrabig"})
	return err
}

func serve(cfg app.Config) error {
	if err := setupLog(cfg.LogLevel); err != nil {
		return err
	}
	ctx, stop := run.Context(context.Background())
	defer stop()

	// A local run starts on an empty checkout; in the image the directory is the mounted volume.
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return fmt.Errorf("data directory: %w", err)
	}
	st, err := store.Open(ctx, filepath.Join(cfg.DataDir, store.FileName))
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	ui, err := web.Handler()
	if err != nil {
		return err
	}
	key, err := account.LoadKey(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("session key: %w", err)
	}
	accounts, err := account.New(account.Options{
		Store:          st,
		Key:            key,
		Open:           cfg.Registration,
		Document:       profile.Document,
		TrustedProxies: cfg.TrustedProxies,
	})
	if err != nil {
		return err
	}
	profiles := &profile.API{Store: st}
	srv := httpx.NewServer(cfg.Addr, app.Build(app.Routes{
		UI: ui,
		API: func(mux *http.ServeMux) {
			accounts.Register(mux)
			profiles.Register(mux, accounts.Require)
		},
		Hosts:          cfg.Hosts,
		TrustedProxies: cfg.TrustedProxies,
		Ready:          []httpx.Check{{Name: "db", Run: st.Ping}},
	}))
	return httpx.ServeReady(ctx, srv, httpDrain, func(a net.Addr) {
		slog.Info("started", "addr", a.String())
	})
}
