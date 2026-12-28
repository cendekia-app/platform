package main

import (
	"context"
	"errors"
	"os"

	"github.com/cendekia-app/platform/apps/backend/adapters/r2"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

func auditJob(ctx context.Context, verify bool) error {
	// ST-08.5 still needs approved immutable storage and retention.
	env := os.Getenv("APP_ENV")
	if os.Getenv("AUDIT_NIGHTLY_ENABLED") != "true" || (env != config.Development && env != config.Local && env != config.Staging) || os.Getenv("AUDIT_RETENTION_DAYS") != "1" {
		return errors.New("digest job disabled or retention lock unavailable")
	}
	clock := value.SystemClock{}
	store, err := r2.New(config.Config{R2AccountID: os.Getenv("R2_ACCOUNT_ID"), R2FilesBucket: os.Getenv("R2_DIGEST_BUCKET"), R2AccessKeyID: os.Getenv("R2_DIGEST_ACCESS_KEY_ID"), R2SecretAccessKey: os.Getenv("R2_DIGEST_SECRET_ACCESS_KEY")}, clock)
	if err != nil || store == nil {
		return errors.New("dedicated digest credentials required")
	}
	raw := os.Getenv("DATABASE_URL")
	if err := db.CheckRole(ctx, raw); err != nil {
		return err
	}
	pool, err := db.OpenPool(ctx, raw, audit.Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	return audit.RunNightly(ctx, pool, clock, obs.NewLogger(os.Stdout, "info"), store, verify)
}
