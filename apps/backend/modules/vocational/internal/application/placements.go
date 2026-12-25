package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

type (
	// PlacementLine is a placement as the list shows it.
	PlacementLine struct {
		PlacementRow
		Name, SupervisorName string
		Needs                d.Needs
	}
	Placements struct {
		Items []PlacementLine
		Today value.Date
	}
	// PlacementPage is one placement with everything recorded about it.
	PlacementPage struct {
		PlacementLine
		Partner    d.Partner
		Journal    []d.Entry
		Visits     []d.Visit
		Assessment d.Assessment
		Goals      []string // what the mentor assesses
		Card       Card
		Mine       bool // the caller supervises it, or is the office
		Today      value.Date
	}
)

// only is the supervisor whose placements the caller may see, or nil for everybody's.
func (c Caller) only() *value.ID {
	if c.All {
		return nil
	}
	return &c.Staff
}

func (s *Service) Placements(ctx context.Context) (Placements, error) {
	me, err := s.School.Caller(ctx, ReadPlacement)
	if err != nil {
		return Placements{}, err
	}
	out := Placements{Today: me.Today}
	var found []PlacementRow
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		found, err = tx.Placements(ctx, me.only(), me.Today.AddDays(-shownDays))
		return err
	})
	if err != nil {
		return out, err
	}
	out.Items, err = s.name(ctx, "listPlacements", found, me.Today)
	return out, err
}

// name adds the names of pupils and supervisors, and logs who was read about.
func (s *Service) name(ctx context.Context, operation string, found []PlacementRow, today value.Date) ([]PlacementLine, error) {
	students, staff := make([]value.ID, len(found)), make([]value.ID, len(found))
	for i, p := range found {
		students[i], staff[i] = p.Student, p.Supervisor
	}
	names, err := s.School.Names(ctx, students)
	if err != nil {
		return nil, err
	}
	supervisors, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, err
	}
	out := make([]PlacementLine, len(found))
	for i, p := range found {
		out[i] = PlacementLine{PlacementRow: p, Name: names[p.Student], SupervisorName: supervisors[p.Supervisor], Needs: p.Needs(p.Follow, today)}
	}
	return out, s.School.Seen(ctx, operation, students)
}

func (s *Service) Placement(ctx context.Context, id value.ID) (PlacementPage, error) {
	me, err := s.School.Caller(ctx, ReadPlacement)
	if err != nil {
		return PlacementPage{}, err
	}
	out := PlacementPage{Today: me.Today}
	var row PlacementRow
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		if row.Placement, err = me.reach(ctx, tx, id); err != nil {
			return err
		}
		if out.Partner, err = tx.Partner(ctx, row.Partner); err != nil {
			return err
		}
		if out.Journal, err = tx.Journal(ctx, id); err != nil {
			return err
		}
		if out.Visits, err = tx.Visits(ctx, id); err != nil {
			return err
		}
		if out.Assessment, err = tx.Assessment(ctx, id); err != nil {
			return err
		}
		out.Goals, err = tx.GoalsAt(ctx, row.Partner)
		return err
	})
	if err != nil {
		return out, err
	}
	if len(out.Goals) == 0 {
		out.Goals = d.StandardGoals
	}
	if out.Card, err = s.School.Card(ctx, row.Student, row.Ends); err != nil {
		return out, err
	}
	row.PartnerName, row.Follow = out.Partner.Name, follow(out.Journal, out.Visits)
	lines, err := s.name(ctx, "getPlacement", []PlacementRow{row}, me.Today)
	if err != nil {
		return out, err
	}
	out.PlacementLine, out.Mine = lines[0], me.All || row.Supervisor == me.Staff
	return out, nil
}

func follow(journal []d.Entry, visits []d.Visit) d.Follow {
	out := d.Follow{Visits: int32(len(visits)), Entries: int32(len(journal))} //nolint:gosec // both are bounded by the days of a placement
	for _, e := range journal {
		if !e.Read {
			out.Unread++
		}
	}
	return out
}

// reach answers ErrNotFound for a placement somebody else supervises (BR-003). It holds the placement until the
// transaction ends.
func (c Caller) reach(ctx context.Context, tx Session, id value.ID) (d.Placement, error) {
	p, err := tx.Placement(ctx, id)
	if err == nil && !c.All && p.Supervisor != c.Staff {
		return d.Placement{}, d.ErrNotFound
	}
	return p, err
}

// Place puts pupils at one partner, all of them or none (FR-003, FR-004).
func (s *Service) Place(ctx context.Context, plan d.Placement, students []value.ID) error {
	me, err := s.School.Caller(ctx, ManagePlacement)
	if err != nil {
		return err
	}
	if plan, err = plan.Clean(); err != nil {
		return err
	}
	if err := s.supervises(ctx, plan.Supervisor, plan.Starts); err != nil {
		return err
	}
	if err := s.active(ctx, students); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		partner, err := tx.Partner(ctx, plan.Partner)
		if err != nil {
			return err
		}
		if err := partner.Takes(plan.Starts); err != nil {
			return err
		}
		if err := tx.HoldPlacements(ctx); err != nil {
			return err
		}
		taken, err := tx.PlacementsOf(ctx, students)
		if err != nil {
			return err
		}
		rows := make([]d.Placement, len(students))
		for i, student := range students {
			p := plan
			p.ID, p.Student, p.Version = value.NewID(), student, 1
			if p.Clashes(taken) {
				return &d.FieldError{Field: studentField(i), Message: "Murid ini sudah punya tempat PKL pada masa itu"}
			}
			rows[i] = p
			taken = append(taken, p)
		}
		if err := tx.AddPlacements(ctx, rows, me.Account, me.At); err != nil {
			return err
		}
		for _, p := range rows {
			if err := tx.Record(ctx, placed("vocational.placement.create", p)); err != nil {
				return err
			}
		}
		return nil
	})
}

func studentField(i int) string { return fmt.Sprintf("body.studentIds[%d]", i) }

func placed(action string, p d.Placement) Change {
	return Change{Action: action, Target: "vocational.placement", ID: p.ID, Fields: map[string]any{"partner": p.Partner.String(), "starts": p.Starts.String(), "ends": p.Ends.String(), "mode": p.Mode}}
}

func (s *Service) supervises(ctx context.Context, staff value.ID, on value.Date) error {
	err := s.School.CanSupervise(ctx, staff, on)
	if errors.Is(err, d.ErrNotFound) {
		return &d.FieldError{Field: "body.supervisorId", Message: "Pilih guru yang bekerja di sekolah ini pada hari pertama"}
	}
	return err
}

// active refuses a list with somebody who is no active pupil, or who is in it twice.
func (s *Service) active(ctx context.Context, students []value.ID) error {
	known, err := s.School.Active(ctx, students)
	if err != nil {
		return err
	}
	for i, id := range students {
		if !known[id] {
			return &d.FieldError{Field: studentField(i), Message: "Murid ini tidak aktif, atau tertulis dua kali"}
		}
		delete(known, id)
	}
	return nil
}

// ChangePlacement takes the supervisor, mentor, last day and way of working from change (FR-005).
func (s *Service) ChangePlacement(ctx context.Context, change d.Placement) error {
	if _, err := s.School.Caller(ctx, ManagePlacement); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.HoldPlacements(ctx); err != nil {
			return err
		}
		p, err := tx.Placement(ctx, change.ID)
		if err != nil {
			return err
		}
		if err := p.Open(); err != nil {
			return err
		}
		if p.Version != change.Version {
			return &d.VersionError{Current: p.Version}
		}
		if p.Supervisor != change.Supervisor {
			if err := s.supervises(ctx, change.Supervisor, p.Starts); err != nil {
				return err
			}
		}
		p.Supervisor, p.Mentor, p.Ends, p.Mode, p.Consent = change.Supervisor, change.Mentor, change.Ends, change.Mode, change.Consent
		if p, err = p.Clean(); err != nil {
			return err
		}
		if err := fits(ctx, tx, p); err != nil {
			return err
		}
		p.Version++
		if err := tx.SavePlacement(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, placed("vocational.placement.update", p))
	})
}

// fits checks a new last day against the pupil's other placements and their journal.
func fits(ctx context.Context, tx Session, p d.Placement) error {
	others, err := tx.PlacementsOf(ctx, []value.ID{p.Student})
	if err != nil {
		return err
	}
	if p.Clashes(others) {
		return &d.FieldError{Field: "body.ends", Message: "Murid ini sudah punya tempat PKL lain pada masa itu"}
	}
	journal, err := tx.Journal(ctx, p.ID)
	if err != nil {
		return err
	}
	if len(journal) > 0 && journal[0].Day.After(p.Ends) {
		return &d.FieldError{Field: "body.ends", Message: "Sudah ada jurnal setelah hari itu"}
	}
	return nil
}

func (s *Service) CancelPlacement(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Caller(ctx, ManagePlacement)
	if err != nil {
		return err
	}
	if reason, err = said(reason); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		p, err := tx.Placement(ctx, id)
		if err != nil {
			return err
		}
		if err := p.Open(); err != nil {
			return err
		}
		if err := tx.CancelPlacement(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "vocational.placement.cancel", Target: "vocational.placement", ID: id})
	})
}

func said(reason string) (string, error) {
	if reason = strings.TrimSpace(reason); reason == "" {
		return "", &d.FieldError{Field: "body.reason", Message: "Tulis alasannya"}
	}
	return reason, nil
}
