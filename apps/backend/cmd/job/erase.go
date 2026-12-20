package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/mail"
	"strings"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
)

// Only an operator executing an approved request may run this maintenance
// command. The request ID is a receipt reference, never an authorization token.
func eraseAddress(ctx context.Context, cfg config.Config, log *slog.Logger, args []string, in io.Reader) error {
	unit, uerr := value.ParseID(args[0])
	request, rerr := value.ParseID(args[1])
	if uerr != nil || rerr != nil || unit == (value.ID{}) || request == (value.ID{}) {
		return errors.New("expected unit and approved request IDs")
	}
	raw, err := io.ReadAll(io.LimitReader(in, 257))
	address := strings.TrimSpace(string(raw))
	parsed, parseErr := mail.ParseAddress(address)
	if err != nil || len(raw) > 256 || len(address) > 254 || parseErr != nil || parsed.Address != address {
		return errors.New("expected one email address on stdin")
	}
	if err := db.CheckRole(ctx, cfg.DatabaseURL); err != nil {
		return errors.New("cannot verify erasure database role")
	}
	var eraser notify.SuppressionEraser
	job := fx.New(app.Kernel(ctx, cfg, log), notify.Module, fx.Populate(&eraser))
	if err := job.Start(ctx); err != nil {
		return errors.New("cannot start notification erasure")
	}
	scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Subject: "job:erase-address", Write: true})
	eraseErr := eraser.EraseSuppression(scoped, address)
	stopErr := job.Stop(context.WithoutCancel(ctx))
	if eraseErr != nil || stopErr != nil {
		return errors.New("notification erasure failed")
	}
	log.InfoContext(ctx, "notification address erased", "unit_id", unit, "request_id", request)
	return nil
}
