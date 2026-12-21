package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// recordSetup writes one audit entry in q's transaction with the fields that
// differ (0007 FR-058). A write that cannot be recorded fails.
func recordSetup(ctx context.Context, trail audit.Service, q *Queries, target, op string, id value.ID, before, after map[string]string) error {
	tx, ok := q.db.(pgx.Tx)
	if !ok || trail == nil {
		return application.ErrAudit
	}
	entry := audit.Entry{Action: target + "." + op, TargetType: target, TargetID: id}
	for _, field := range slices.Sorted(maps.Keys(after)) {
		old, had := before[field]
		if had && old == after[field] {
			continue
		}
		next, err := json.Marshal(after[field])
		if err != nil {
			return fmt.Errorf("encode %s: %w", field, err)
		}
		change := audit.Change{Field: field, New: next}
		if had {
			if change.Old, err = json.Marshal(old); err != nil {
				return fmt.Errorf("encode %s: %w", field, err)
			}
		}
		entry.Changes = append(entry.Changes, change)
	}
	if err := trail.Record(ctx, tx, entry); err != nil {
		return application.ErrAudit
	}
	return nil
}

// The audit policy hides every field called "name", which may be a person's, so
// these are recorded as "label".
func yearFields(y domain.SchoolYear) map[string]string {
	return map[string]string{
		"label": y.Name, "startsOn": y.Period.Start.String(), "endsOn": y.Period.End.String(), "status": string(y.Status),
		"semester1StartsOn": y.Semesters[0].Period.Start.String(), "semester1EndsOn": y.Semesters[0].Period.End.String(),
		"semester2StartsOn": y.Semesters[1].Period.Start.String(), "semester2EndsOn": y.Semesters[1].Period.End.String(),
	}
}

func semesterFields(s domain.Semester) map[string]string {
	return map[string]string{"startsOn": s.Period.Start.String(), "endsOn": s.Period.End.String()}
}

func gradeFields(g domain.GradeLevel) map[string]string {
	return map[string]string{
		"code": g.Code, "label": g.Name, "position": strconv.Itoa(int(g.Position)), "archived": strconv.FormatBool(g.Archived),
	}
}
