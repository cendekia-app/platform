package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

// NewRelay shares the worker subscriptions and outbox list with nightly recovery.
func NewRelay(ctx context.Context, lc fx.Lifecycle, cfg config.Config, log *slog.Logger, bus event.Bus, in OutboxesIn) (*event.Relay, error) {
	schemas := make([]string, len(in.All))
	for i, o := range in.All {
		schemas[i] = o.Schema
	}
	pool, err := db.OpenPool(ctx, cfg.DatabaseURL, "public", cfg.DBMaxConns)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.StopHook(pool.Close))
	return &event.Relay{Pool: pool, Schemas: schemas, Bus: bus, Log: log}, nil
}

type Invoker interface{ Valid(*http.Request) bool }

func relayHandler(auth Invoker, drain func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /internal/relay", func(w http.ResponseWriter, r *http.Request) {
		if auth == nil || !auth.Valid(r) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err := drain(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

type workerIdentity struct {
	fx.In
	Invoker Invoker `optional:"true"`
}

// Work retains polling until the authenticated Cloud Tasks target is configured.
var Work = fx.Options(fx.Provide(NewRelay), fx.Invoke(func(lc fx.Lifecycle, cfg config.Config, log *slog.Logger, relay *event.Relay, identity workerIdentity) {
	srv := server.New(fmt.Sprintf(":%d", cfg.Port), "worker", relayHandler(identity.Invoker, relay.Drain))
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := guardRole(ctx, cfg, log); err != nil {
				return err
			}
			if !cfg.IsLocal() && cfg.RelayURL != "" {
				return server.Start(ctx, srv, log)
			}
			var run context.Context
			run, cancel = context.WithCancel(context.WithoutCancel(ctx))
			go func() { defer close(done); relay.Run(run, time.Second) }()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if !cfg.IsLocal() && cfg.RelayURL != "" {
				return server.Stop(ctx, srv, log)
			}
			cancel()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
}))
