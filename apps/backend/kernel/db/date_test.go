package db_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestStoredDateUsesUTC(t *testing.T) {
	t.Parallel()
	instant := time.Date(2028, 2, 29, 17, 0, 0, 0, time.UTC)
	day := db.ReadDate(pgtype.Date{Time: instant, Valid: true})
	if day.String() != "2028-02-29" || value.DayOf(instant).String() != "2028-03-01" {
		t.Errorf("stored date %s, school date %s", day, value.DayOf(instant))
	}
	got := db.RequiredDate(day)
	if !got.Valid || got.Time != time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC) {
		t.Errorf("stored date = %+v", got)
	}
}
