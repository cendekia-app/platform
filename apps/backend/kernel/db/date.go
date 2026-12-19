package db

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// RequiredDate encodes a non-null date column at midnight UTC.
func RequiredDate(d value.Date) pgtype.Date {
	return pgtype.Date{Time: d.MidnightUTC(), Valid: true}
}

// ReadDate reads the UTC day stored in a non-null date column.
func ReadDate(d pgtype.Date) value.Date { return value.DateFromUTC(d.Time) }
