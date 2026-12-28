package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// Service serves the staff of a unit.
type Service struct {
	School School
	Store  Store
}

type (
	// Resident is a pupil in a bed, with what staff outside the health post may know today.
	Resident struct {
		Named
		Room      value.ID
		Leave     *d.Leave     // when the pupil is outside
		Late      bool         // outside after the moment agreed
		Condition *d.Condition // rests or was referred
	}
	// House is a dormitory with the names that go with it.
	House struct {
		d.Dormitory
		Caretaker string // empty when the staff record is gone
		Residents []Resident
	}
	Houses struct {
		Items []House
		Today value.Date
	}
)

// Houses lists the dormitories the caller takes care of or manages, with who is where (FR-004).
func (s *Service) Houses(ctx context.Context) (Houses, error) {
	me, err := s.School.Caller(ctx, ReadDormitory)
	if err != nil {
		return Houses{}, err
	}
	var found houseFacts
	if err := s.Store.Within(ctx, func(tx Session) error { return found.read(ctx, tx, me) }); err != nil {
		return Houses{}, err
	}
	out := Houses{Today: me.Today}
	if out.Items, err = s.houses(ctx, found, me); err != nil {
		return out, err
	}
	seen := make([]value.ID, len(found.stays))
	for i, x := range found.stays {
		seen[i] = x.Student
	}
	return out, s.School.Seen(ctx, "listDormitories", "people.student", seen)
}

type houseFacts struct {
	dormitories []d.Dormitory
	stays       []d.Stay // of those dormitories
	leaves      []d.Leave
	conditions  []d.Condition
}

func (f *houseFacts) read(ctx context.Context, tx Session, me Caller) (err error) {
	if f.dormitories, err = tx.Dormitories(ctx); err != nil {
		return err
	}
	f.dormitories = slices.DeleteFunc(f.dormitories, func(x d.Dormitory) bool { return !me.caresFor(x.Staff) })
	if f.stays, err = tx.Stays(ctx); err != nil {
		return err
	}
	f.stays = slices.DeleteFunc(f.stays, func(x d.Stay) bool {
		return !slices.ContainsFunc(f.dormitories, func(h d.Dormitory) bool { return h.ID == x.Dormitory })
	})
	if f.leaves, err = tx.Leaves(ctx, me.At); err != nil {
		return err
	}
	f.conditions, err = tx.Conditions(ctx, me.Today)
	return err
}

func (s *Service) houses(ctx context.Context, f houseFacts, me Caller) ([]House, error) {
	staff, students := make([]value.ID, len(f.dormitories)), make([]value.ID, len(f.stays))
	for i, x := range f.dormitories {
		staff[i] = x.Staff
	}
	stayOf := make(map[value.ID]d.Stay, len(f.stays))
	for i, x := range f.stays {
		students[i], stayOf[x.Student] = x.Student, x
	}
	caretakers, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, err
	}
	pupils, err := s.School.Students(ctx, students)
	if err != nil {
		return nil, err
	}
	in := map[value.ID][]Resident{}
	for _, p := range pupils {
		stay := stayOf[p.ID]
		in[stay.Dormitory] = append(in[stay.Dormitory], f.resident(p, stay.Room, me))
	}
	out := make([]House, len(f.dormitories))
	for i, x := range f.dormitories {
		out[i] = House{Dormitory: x, Caretaker: caretakers[x.Staff], Residents: in[x.ID]}
	}
	return out, nil
}

func (f houseFacts) resident(p Named, room value.ID, me Caller) Resident {
	r := Resident{Named: p, Room: room}
	for i, l := range f.leaves {
		if l.Student == p.ID && l.State == d.Outside {
			r.Leave, r.Late = &f.leaves[i], l.Late(me.At)
		}
	}
	for i, c := range f.conditions {
		if c.Student == p.ID {
			r.Condition = &f.conditions[i]
		}
	}
	return r
}

// SaveHouse makes a dormitory, or changes the one with x.ID at version x.Version (FR-001, FR-003).
func (s *Service) SaveHouse(ctx context.Context, x d.Dormitory) (value.ID, error) {
	me, err := s.School.Caller(ctx, ManageDormitory)
	if err != nil {
		return x.ID, err
	}
	if !me.All {
		return x.ID, d.ErrNotFound
	}
	if x, err = x.Clean(); err != nil {
		return x.ID, err
	}
	if !x.Archived {
		if err := s.School.Works(ctx, x.Staff, me.Today); err != nil {
			return x.ID, err
		}
	}
	action := "boarding.dormitory.update"
	if x.Version == 0 {
		x.ID, action = value.NewID(), "boarding.dormitory.create"
	}
	x.Version++
	return x.ID, s.Store.Within(ctx, func(tx Session) error {
		if err := tx.HoldBeds(ctx); err != nil {
			return err
		}
		if x.Version > 1 {
			if err := keepsResidents(ctx, tx, x); err != nil {
				return err
			}
		}
		if err := tx.SaveDormitory(ctx, x); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "boarding.dormitory", ID: x.ID, Fields: map[string]any{"rooms": len(x.Rooms), "archived": x.Archived}})
	})
}

func keepsResidents(ctx context.Context, tx DormitorySession, x d.Dormitory) error {
	houses, err := tx.Dormitories(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(houses, func(h d.Dormitory) bool { return h.ID == x.ID })
	if i < 0 {
		return d.ErrNotFound
	}
	for _, r := range x.Rooms {
		if _, err := houses[i].Room(r.ID); err != nil && !r.New {
			return err
		}
	}
	stays, err := tx.Stays(ctx)
	if err != nil {
		return err
	}
	taken := map[value.ID]int32{}
	for _, s := range stays {
		if s.Dormitory == x.ID {
			taken[s.Room]++
		}
	}
	return x.Replaces(houses[i], taken)
}

// SetRoom gives a pupil a bed, or takes it away when room is nil (FR-002).
func (s *Service) SetRoom(ctx context.Context, student value.ID, room *value.ID) error {
	me, err := s.School.Caller(ctx, MoveResident)
	if err != nil {
		return err
	}
	gender := ""
	if room != nil {
		if gender, err = s.School.Gender(ctx, student); err != nil {
			return err
		}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.HoldBeds(ctx); err != nil {
			return err
		}
		houses, err := tx.Dormitories(ctx)
		if err != nil {
			return err
		}
		if err := mayMoveOut(ctx, tx, me, houses, student, room == nil); err != nil {
			return err
		}
		if room != nil {
			if err := acceptIn(ctx, tx, me, houses, *room, gender, student); err != nil {
				return err
			}
		}
		if err := tx.EndStay(ctx, student, me.Account, me.At); err != nil {
			return err
		}
		if room != nil {
			if err := tx.StartStay(ctx, student, *room, me.Account, me.At); err != nil {
				return err
			}
		}
		return tx.Record(ctx, Change{Action: "boarding.resident.update", Target: "people.student", ID: student, Fields: map[string]any{"resident": room != nil}})
	})
}

// mayMoveOut refuses a caretaker who takes a pupil from somebody else's dormitory. A pupil with an open leave keeps the
// bed, else nobody would look for them.
func mayMoveOut(ctx context.Context, tx Session, me Caller, houses []d.Dormitory, student value.ID, leaving bool) error {
	stay, err := tx.StayOf(ctx, student)
	if err != nil {
		if leaving {
			return err
		}
		return ignoreNotResident(err)
	}
	if !slices.ContainsFunc(houses, func(h d.Dormitory) bool { return h.ID == stay.Dormitory && me.caresFor(h.Staff) }) {
		return d.ErrNotFound
	}
	if !leaving {
		return nil
	}
	open, err := tx.Leaves(ctx, me.At)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(open, func(l d.Leave) bool { return l.Student == student && l.Open(me.At) }) {
		return d.ErrLeaveOpen
	}
	return nil
}

func acceptIn(ctx context.Context, tx Session, me Caller, houses []d.Dormitory, room value.ID, gender string, student value.ID) error {
	for _, h := range houses {
		if _, err := h.Room(room); err != nil || !me.caresFor(h.Staff) {
			continue
		}
		stays, err := tx.Stays(ctx)
		if err != nil {
			return err
		}
		var taken int32
		for _, x := range stays {
			if x.Room == room && x.Student != student {
				taken++
			}
		}
		return h.Accept(room, gender, taken)
	}
	return d.ErrNotFound
}
