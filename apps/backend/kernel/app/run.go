package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
)

// ShutdownTimeout is how long in-flight work may drain after SIGTERM; Cloud
// Run kills the instance 10 s after sending it.
const ShutdownTimeout = 9 * time.Second

// Boot loads the config and builds the logger every command starts with.
// APP_VERSION names a release; any other build is named after its commit.
func Boot() (config.Config, *slog.Logger, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, nil, err
	}
	if cfg.Version == "dev" {
		cfg.Version = BuildVersion()
	}
	log := obs.NewLogger(os.Stdout, cfg.LogLevel)
	// Code without an injected logger (problem.go) writes to the same place.
	slog.SetDefault(log)
	return cfg, log, nil
}

// RunUntilSignal starts an application built from opts with tracing for
// service, runs it until SIGINT or SIGTERM, then drains it.
func RunUntilSignal(ctx context.Context, cfg config.Config, service string, opts ...fx.Option) error {
	shutdown, err := obs.Setup(ctx, obs.Options{
		Service: service, Version: cfg.Version, Env: cfg.Env, OTLPEndpoint: cfg.OTLPEndpoint,
	})
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.WithoutCancel(ctx)) }()

	a := fx.New(append(opts, fx.StopTimeout(ShutdownTimeout))...)
	if err := a.Start(ctx); err != nil {
		return fmt.Errorf("start: %w", err)
	}
	stop, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()

	stopCtx, done := context.WithTimeout(context.WithoutCancel(ctx), ShutdownTimeout)
	defer done()
	if err := a.Stop(stopCtx); err != nil {
		return fmt.Errorf("stop: %w", err)
	}
	return nil
}
