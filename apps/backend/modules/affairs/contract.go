package affairs

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Each flag opens its part of student affairs for a unit (0042). Counselling waits for the data protection impact assessment.
const (
	StudentLifeFlag = "affairs.student_life"
	CounsellingFlag = "affairs.counselling"
)

// PupilFact excludes free text from incidents and all counselling content.
type PupilFact struct {
	Day   value.Date
	Title string
}

func AwardsOf(ctx context.Context, tx db.TenantTx, student value.ID, first, last value.Date) ([]PupilFact, error) {
	return db.List(ctx, tx, "read pupil awards", `SELECT a.achieved_on,a.title FROM affairs.achievement a
 JOIN affairs.achievement_pupil p ON (p.unit_id,p.achievement_id)=(a.unit_id,a.id)
 WHERE a.unit_id=tenancy.current_unit() AND p.student_id=$1 AND a.achieved_on BETWEEN $2 AND $3`, []any{student, first, last}, pgx.RowToStructByPos[PupilFact])
}

func ConfirmedIncidents(ctx context.Context, tx db.TenantTx, student value.ID, first, last value.Date) ([]PupilFact, error) {
	return db.List(ctx, tx, "read confirmed incidents", `SELECT happened_on,rule_title FROM affairs.incident
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND outcome='confirmed' AND happened_on BETWEEN $2 AND $3`, []any{student, first, last}, pgx.RowToStructByPos[PupilFact])
}
