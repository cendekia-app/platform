package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func (s *EnrolmentStore) Transferred(ctx context.Context, e event.Event) error {
	var p people.StudentTransferredV1
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return event.Poison(fmt.Errorf("decode student transfer: %w", err))
	}
	if p.Direction == "in" {
		return nil
	}
	if p.Direction != "out" {
		return event.Poison(errors.New("invalid transfer direction"))
	}
	return s.status(ctx, e, people.StudentStatusChangedV1{UnitID: p.UnitID, StudentID: p.StudentID, EffectiveOn: p.EffectiveOn, StatusEntryID: p.StatusEntryID, Event: "transferred_out"})
}

func (s *EnrolmentStore) StatusChanged(ctx context.Context, e event.Event) error {
	var p people.StudentStatusChangedV1
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return event.Poison(fmt.Errorf("decode student status: %w", err))
	}
	switch p.Event {
	case "graduated", "withdrawn":
	case "reinstated":
		if p.ReversesEntryID == nil {
			return event.Poison(errors.New("missing reversed entry"))
		}
	default:
		return event.Poison(errors.New("invalid student status change"))
	}
	return s.status(ctx, e, p)
}

// affected is an enrolment a departure or a reinstatement touches, with the class group it sat in at the exit.
type affected struct {
	ID, Group value.ID
	First     value.Date
	EndedOn   *value.Date
}

// status ends every active enrolment of the student that has not finished by the leaving date, or reopens the ones
// that leaving ended. A permanently invalid event is poison: retrying it can never succeed.
func (s *EnrolmentStore) status(ctx context.Context, e event.Event, p people.StudentStatusChangedV1) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) {
		return tenancy.ErrForbidden
	}
	if scope.Unit != e.UnitID || p.UnitID != scope.Unit {
		return event.Poison(tenancy.ErrForbidden)
	}
	if p.StudentID == (value.ID{}) || p.StatusEntryID == (value.ID{}) || p.EffectiveOn.IsZero() {
		return event.Poison(errors.New("incomplete student status"))
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	return event.Once(ctx, s.pool, "roster.student_status", e, func(ctx context.Context, tx pgx.Tx) error {
		q := New(tx)
		if err := lockGroups(ctx, q, scope.Unit); err != nil {
			return err
		}
		found, err := affectedEnrolments(ctx, tx, p)
		if err != nil {
			return err
		}
		for _, a := range found {
			r, err := loadEnrolment(ctx, q, a.ID)
			if err != nil {
				return err
			}
			r.Group = a.Group
			if p.Event == "reinstated" {
				err = s.reopen(ctx, q, r, a, p.EffectiveOn)
			} else {
				err = s.leave(ctx, q, r, a, p)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func affectedEnrolments(ctx context.Context, tx pgx.Tx, p people.StudentStatusChangedV1) ([]affected, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (e.id) e.id,p.class_group_id,
 (SELECT min(f.effective_from) FROM placement f WHERE (f.unit_id,f.enrolment_id)=(e.unit_id,e.id)),e.ended_on
 FROM enrolment e JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 JOIN school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id) AND y.status<>'closed'
 JOIN placement p ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 WHERE e.unit_id=tenancy.current_unit() AND e.student_id=$1 AND s.ends_on>=$2
 AND (($3::uuid IS NULL AND e.status='active') OR (e.status='ended' AND e.ended_by_entry_id=$3))
 ORDER BY e.id,(p.effective_from<=coalesce(e.ended_on,$2)) DESC,p.revision DESC`, p.StudentID, p.EffectiveOn, p.ReversesEntryID)
	if err != nil {
		return nil, fmt.Errorf("find affected enrolments: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[affected])
	if err != nil {
		return nil, fmt.Errorf("collect affected enrolments: %w", err)
	}
	return found, nil
}

// leave ends the enrolment on the leaving date. An exit before the first placement moves to it, or that placement
// would drop out of the history.
func (s *EnrolmentStore) leave(ctx context.Context, q *Queries, r domain.Enrolment, a affected, p people.StudentStatusChangedV1) error {
	on := p.EffectiveOn
	if on.Before(a.First) {
		on = a.First
	}
	r.Ended = &on
	r.Reason = p.Event
	return s.end(ctx, q, r, "", &p.StatusEntryID)
}

// reopen puts a student back in the class group they left. The new placement starts on the reinstatement date, or
// on the exit date when the exit was later, and supersedes any placement that starts the same day.
func (s *EnrolmentStore) reopen(ctx context.Context, q *Queries, r domain.Enrolment, a affected, on value.Date) error {
	exit := a.EndedOn
	if err := advance(ctx, q, r); err != nil {
		return err
	}
	r.Version++
	r.From = on
	if exit != nil && on.Before(*exit) {
		r.From = *exit
	}
	return s.place(ctx, q, r, value.ID{}, "reopened", exit, r.Reason)
}
