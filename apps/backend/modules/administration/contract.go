package administration

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// OfficeFlag opens letters and graduation documents for a unit (0043).
const OfficeFlag = "administration.office"

// Number series of the module, numbered through setting so that each school keeps its own format.
const (
	incomingSeries   = "administration.incoming"
	letterSeries     = "administration.letter"
	transcriptSeries = "administration.transcript"
)

// IssuedLetter contains the reference a staff member can look up in the office.
type IssuedLetter struct {
	Day    value.Date
	Number string
}

func IssuedLetters(ctx context.Context, tx db.TenantTx, student value.ID, first, last value.Date) ([]IssuedLetter, error) {
	return db.List(ctx, tx, "read issued letter numbers", `SELECT issued_on,number FROM administration.letter
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND state='issued' AND issued_on BETWEEN $2 AND $3`, []any{student, first, last}, pgx.RowToStructByPos[IssuedLetter])
}
