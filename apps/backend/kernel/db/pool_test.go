package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
)

func TestInTenantBatchRequiresScope(t *testing.T) {
	t.Parallel()
	err := db.InTenantBatch(context.Background(), nil, func(*pgx.Batch) {})
	if !errors.Is(err, db.ErrNoUnit) {
		t.Fatalf("want ErrNoUnit, got %v", err)
	}
}

func TestInConsoleBatchRequiresScope(t *testing.T) {
	t.Parallel()
	err := db.InConsoleBatch(context.Background(), nil, func(*pgx.Batch) {})
	if !errors.Is(err, db.ErrNoConsole) {
		t.Fatalf("want ErrNoConsole, got %v", err)
	}
}
