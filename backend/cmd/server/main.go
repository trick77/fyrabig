// Command server runs the app: sign-in, the profile API and the UI.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/trick77/ship/kit/httpx"
	"github.com/trick77/ship/kit/logging"
	"github.com/trick77/ship/kit/run"
	"github.com/trick77/ship/kit/version"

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
}

func serve(cfg app.Config) error {
	if _, err := logging.Setup(logging.Options{Level: cfg.LogLevel, LevelVar: "BACKEND_LOG_LEVEL"}); err != nil {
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
		Hosts: cfg.Hosts,
		Ready: []httpx.Check{{Name: "db", Run: st.Ping}},
	}))
	slog.Info("listening", "addr", cfg.Addr, "version", version.String())
	return httpx.Serve(ctx, srv, httpDrain)
}
