package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// GatePupil is a child with what is in force for them on a day, and what was voided.
type GatePupil struct {
	Named
	Arrival, Pickup *d.GateRecord
	Voided          []d.GateRecord
}

// GateDay is one class at the gate.
type GateDay struct {
	Class  Named
	Day    value.Date
	Today  value.Date
	Pupils []GatePupil
	Staff  map[value.ID]string
}

// Classes lists the classes the caller reaches under permission.
func (s *Service) Classes(ctx context.Context) (Caller, []Named, error) {
	me, err := s.School.Caller(ctx, ReadGate)
	if err != nil {
		return me, nil, err
	}
	out, err := s.reached(ctx, me)
	return me, out, err
}

// Gate shows who arrived and who left (FR-001).
func (s *Service) Gate(ctx context.Context, class value.ID, day value.Date) (GateDay, error) {
	me, c, err := s.class(ctx, class, ReadGate)
	if err != nil {
		return GateDay{}, err
	}
	if day.IsZero() {
		day = me.Today
	}
	out := GateDay{Class: c, Day: day, Today: me.Today}
	pupils, err := s.School.Pupils(ctx, class, day)
	if err != nil {
		return out, err
	}
	var records []d.GateRecord
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		records, err = tx.GateDay(ctx, ids(pupils), day)
		return err
	}); err != nil {
		return out, err
	}
	out.Pupils = gatePupils(pupils, records)
	if out.Staff, err = s.School.StaffNames(ctx, recorders(records)); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getClassGate", ids(pupils))
}

func gatePupils(pupils []Named, records []d.GateRecord) []GatePupil {
	out := make([]GatePupil, len(pupils))
	for i, p := range pupils {
		out[i].Named = p
		for _, r := range records {
			switch {
			case r.Student != p.ID:
			case r.Voided:
				out[i].Voided = append(out[i].Voided, r)
			case r.Kind == d.Arrival:
				out[i].Arrival = &r
			default:
				out[i].Pickup = &r
			}
		}
	}
	return out
}

func recorders(records []d.GateRecord) []value.ID {
	var out []value.ID
	for _, r := range records {
		if r.Staff != nil && !slices.Contains(out, *r.Staff) {
			out = append(out, *r.Staff)
		}
	}
	return out
}

// Arrive records that children of one class arrived now. A child who already has an arrival keeps it.
func (s *Service) Arrive(ctx context.Context, class value.ID, students []value.ID) error {
	me, _, err := s.class(ctx, class, RecordGate)
	if err != nil {
		return err
	}
	pupils, err := s.School.Pupils(ctx, class, me.Today)
	if err != nil {
		return err
	}
	known := ids(pupils)
	for _, id := range students {
		if !slices.Contains(known, id) {
			return d.ErrNotFound
		}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		added := 0
		for _, id := range students {
			ok, err := tx.AddGateRecord(ctx, d.GateRecord{ID: value.NewID(), Student: id, Class: class, Day: me.Today, Kind: d.Arrival, At: me.At, Staff: optional(me.Staff)}, me.Account, "")
			if err != nil {
				return err
			}
			if ok {
				added++
			}
		}
		if added == 0 {
			return nil
		}
		return tx.Record(ctx, Change{Action: "preschool.arrival.create", Target: "roster.class_group", ID: class, Fields: map[string]any{"pupils": added}})
	})
}

// Handover names who stands at the gate; one of Guardian and Permit is set.
type Handover struct {
	Student          value.ID
	Guardian, Permit *value.ID
	IdentityChecked  bool
}

// HandOver records a pickup after checking again who may collect the child (FR-003, FR-004).
func (s *Service) HandOver(ctx context.Context, h Handover, key string) (d.GateRecord, bool, error) {
	me, class, err := s.child(ctx, h.Student, RecordGate)
	if err != nil {
		return d.GateRecord{}, false, err
	}
	guardians, err := s.School.Guardians(ctx, h.Student, me.Today)
	if err != nil {
		return d.GateRecord{}, false, err
	}
	record := d.GateRecord{ID: value.NewID(), Student: h.Student, Class: class, Day: me.Today, Kind: d.Pickup, At: me.At, Staff: optional(me.Staff), IdentityChecked: h.IdentityChecked}
	replay := false
	err = s.Store.Within(ctx, func(tx Session) error {
		if err := tx.HoldChild(ctx, h.Student); err != nil {
			return err
		}
		if before, err := tx.PickupByKey(ctx, h.Student, key); !errors.Is(err, d.ErrNotFound) {
			record, replay = before, true
			if err == nil && !before.SamePickup(h.Student, h.Guardian, h.Permit) {
				return d.ErrKeyReused
			}
			return err
		}
		permits, err := tx.Permits(ctx, h.Student, me.Today)
		if err != nil {
			return err
		}
		if record.Collector, err = d.Choose(d.MayCollect(guardians, permits, me.Today), h.Guardian, h.Permit, h.IdentityChecked); err != nil {
			return err
		}
		added, err := tx.AddGateRecord(ctx, record, me.Account, key)
		if err != nil {
			return err
		}
		if !added {
			return d.ErrRecorded
		}
		return tx.Record(ctx, Change{Action: "preschool.pickup.create", Target: "people.student", ID: h.Student, Fields: map[string]any{"byGuardian": h.Guardian != nil}})
	})
	return record, replay, err
}

// VoidRecord takes back a wrong record of today; it stays readable (FR-008).
func (s *Service) VoidRecord(ctx context.Context, id value.ID, reason string) error {
	var record d.GateRecord
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		record, err = tx.GateRecord(ctx, id)
		return err
	}); err != nil {
		return err
	}
	me, _, err := s.child(ctx, record.Student, VoidGate)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.HoldChild(ctx, record.Student); err != nil {
			return err
		}
		current, err := tx.GateRecord(ctx, id)
		if err != nil {
			return err
		}
		voided, err := current.Void(me.Today, reason)
		if err != nil {
			return err
		}
		if err := tx.VoidGateRecord(ctx, voided, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "preschool.gate_record.void", Target: "preschool.gate_record", ID: id, Fields: map[string]any{"kind": voided.Kind}})
	})
}
