package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PostingCalendar supplies a posting date in the journal transaction.
type PostingCalendar interface {
	PostingDate(ctx context.Context, tx pgx.Tx) (value.Date, error)
}
