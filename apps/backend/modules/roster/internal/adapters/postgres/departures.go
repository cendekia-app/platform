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
)

func (s *EnrolmentStore) Transferred(ctx context.Context, e event.Event) error {
	var p people.StudentTransferredV1
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return fmt.Errorf("decode student transfer: %w", err)
	}
	if p.Direction == "in" {
		return nil
	}
	if p.Direction != "out" {
		return errors.New("invalid transfer direction")
	}
	return s.status(ctx, e, people.StudentStatusChangedV1{UnitID: p.UnitID, StudentID: p.StudentID, EffectiveOn: p.EffectiveOn, StatusEntryID: p.StatusEntryID, Event: "transferred_out"})
}

func (s *EnrolmentStore) StatusChanged(ctx context.Context, e event.Event) error {
	var p people.StudentStatusChangedV1
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return fmt.Errorf("decode student status: %w", err)
	}
	switch p.Event {
	case "graduated", "withdrawn":
	case "reinstated":
		if p.ReversesEntryID == nil {
			return errors.New("missing reversed entry")
		}
	default:
		return errors.New("invalid student status change")
	}
	return s.status(ctx, e, p)
}

func (s *EnrolmentStore) status(ctx context.Context, e event.Event, p people.StudentStatusChangedV1) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || scope.Unit != e.UnitID || p.UnitID != scope.Unit {
		return tenancy.ErrForbidden
	}
	if p.StudentID == (value.ID{}) || p.StatusEntryID == (value.ID{}) || p.EffectiveOn.IsZero() {
		return errors.New("incomplete student status")
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	return event.Once(ctx, s.pool, "roster.student_status", e, func(ctx context.Context, tx pgx.Tx) error {
		q := New(tx)
		if err := lockGroups(ctx, q, scope.Unit); err != nil {
			return err
		}
		var id, group value.ID
		err := tx.QueryRow(ctx, `SELECT e.id,p.class_group_id FROM enrolment e JOIN semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 JOIN placement p ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id)
 WHERE e.unit_id=tenancy.current_unit() AND e.student_id=$1 AND $2 BETWEEN s.starts_on AND s.ends_on
 AND (($3::uuid IS NULL AND e.status='active') OR (e.status='ended' AND e.ended_by_entry_id=$3 AND e.ended_on<=$2))
 ORDER BY (p.effective_from<=coalesce(e.ended_on,$2)) DESC,p.revision DESC LIMIT 1`, p.StudentID, p.EffectiveOn, p.ReversesEntryID).Scan(&id, &group)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find affected enrolment: %w", err)
		}
		r, err := loadEnrolment(ctx, q, id)
		if err != nil {
			return err
		}
		r.Group = group
		if p.Event != "reinstated" {
			r.Ended = &p.EffectiveOn
			r.Reason = p.Event
			return s.end(ctx, q, r, "", &p.StatusEntryID)
		}
		if err := advance(ctx, q, r); err != nil {
			return err
		}
		r.Version++
		r.From = p.EffectiveOn
		return s.place(ctx, q, r, value.ID{}, "reopened", r.Ended, r.Reason)
	})
}
