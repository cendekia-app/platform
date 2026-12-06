package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
)

// relayInterval is how often an idle relay looks for new events.
const relayInterval = time.Second

// Work runs the worker: the outbox relay, which hands every module's events to
// the handlers subscribed on the bus. It connects as a member of
// cendekia_relay.
var Work = fx.Invoke(func(lc fx.Lifecycle, cfg config.Config, log *slog.Logger, bus event.Bus, in OutboxesIn) {
	schemas := make([]string, len(in.All))
	for i, o := range in.All {
		schemas[i] = o.Schema
	}
	var (
		pool   *pgxpool.Pool
		cancel context.CancelFunc
		done   = make(chan struct{})
	)
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := guardRole(ctx, cfg, log); err != nil {
				return err
			}
			p, err := db.OpenPool(ctx, cfg.DatabaseURL, "public", cfg.DBMaxConns)
			if err != nil {
				return err
			}
			pool = p
			var runCtx context.Context
			runCtx, cancel = context.WithCancel(context.WithoutCancel(ctx))
			relay := &event.Relay{Pool: pool, Schemas: schemas, Bus: bus, Log: log}
			go func() {
				defer close(done)
				relay.Run(runCtx, relayInterval)
			}()
			log.InfoContext(ctx, "worker started", "outboxes", schemas)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			select {
			case <-done:
			case <-ctx.Done():
			}
			pool.Close()
			return nil
		},
	})
})
