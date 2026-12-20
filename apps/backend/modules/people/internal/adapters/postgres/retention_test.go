package postgres

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestRetentionErrorOmitsRowData(t *testing.T) {
	t.Parallel()
	cause := &pgconn.PgError{Message: "synthetic identifier", Detail: "synthetic failing row"}
	err := retentionError("purge", fmt.Errorf("batch: %w", cause))
	if err.Error() != "purge: *pgconn.PgError" {
		t.Fatal("retention failure must report only the operation and error class")
	}
}
