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

func groupFields(g domain.ClassGroup) map[string]string {
	capacity := ""
	if g.Capacity != nil {
		capacity = strconv.Itoa(int(*g.Capacity))
	}
	return map[string]string{"schoolYearId": g.SchoolYearID.String(), "gradeLevelId": g.GradeLevelID.String(), "label": g.Name, "capacity": capacity, "archived": strconv.FormatBool(g.Archived)}
}

func assignmentFields(h domain.HomeroomAssignment) map[string]string {
	staff := ""
	if h.StaffID != nil {
		staff = h.StaffID.String()
	}
	return map[string]string{"staffId": staff, "effectiveFrom": h.EffectiveFrom.String()}
}

func (s *GroupStore) auditGroup(ctx context.Context, q *Queries, previous, g domain.ClassGroup) error {
	op := "update"
	before, after := groupFields(previous), groupFields(g)
	switch {
	case g.Version == 1:
		op = "create"
		before = nil
		maps.Copy(after, assignmentFields(g.History[0]))
	case g.Archived && !previous.Archived:
		op = "archive"
	case len(g.History) > len(previous.History):
		op = "homeroom"
		next := g.History[len(g.History)-1]
		prior, _ := previous.Homeroom(next.EffectiveFrom)
		before, after = assignmentFields(prior), assignmentFields(next)
	}
	return recordSetup(ctx, s.trail, q, "roster.class_group", op, g.ID, before, after)
}

// The title and the note are free text and may name a person, so they stay out of the trail.
func eventFields(e domain.SchoolEvent) map[string]string {
	return map[string]string{
		"kind": string(e.Kind), "startsOn": e.Period.Start.String(), "endsOn": e.Period.End.String(),
		"removed": strconv.FormatBool(e.Removed),
	}
}
