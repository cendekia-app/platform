package event

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
)

// Once runs fn for event e at most once per handler, in one transaction with
// the record that it ran, so a redelivered event is skipped. ctx carries the
// event's unit scope (the relay sets it). The consuming module owns the
// inbox table in its schema:
//
//	CREATE TABLE inbox (
//	    event_id     uuid NOT NULL,
//	    handler      text NOT NULL,
//	    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
//	    processed_at timestamptz NOT NULL DEFAULT now(),
//	    PRIMARY KEY (event_id, handler)
//	);  -- plus the tenancy policy and a SELECT, INSERT grant to cendekia_app
func Once(ctx context.Context, pool *pgxpool.Pool, handler string, e Event, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("inbox %s: %w", handler, err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		return fmt.Errorf("inbox %s: %w", handler, err)
	}
	tag, err := tx.Exec(ctx, `INSERT INTO inbox (event_id, handler) VALUES ($1, $2) ON CONFLICT DO NOTHING`, e.ID, handler)
	if err != nil {
		return fmt.Errorf("inbox %s: record %s: %w", handler, e.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return nil // already processed
	}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("inbox %s: commit: %w", handler, err)
	}
	return nil
}
