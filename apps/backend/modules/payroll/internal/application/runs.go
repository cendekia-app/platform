package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

// RunSummary is a run with its totals, as the list shows it.
type RunSummary struct {
	d.Run
	People        int32
	Net, Tax      value.Rupiah
	Contributions value.Rupiah // both sides, to BPJS
}

// SlipView is a slip with the name and what the person was paid the month before.
type SlipView struct {
	d.Slip
	Name   string
	Before *value.Rupiah // absent for somebody who was not on the last finished run
}

// RunView is a month with every slip and who worked here without a pay setup.
type RunView struct {
	RunSummary
	Slips    []SlipView
	Missing  []Colleague
	Journal  []d.Entry
	OwnRun   bool // the reader prepared it, so somebody else decides
	Followed bool // a later month was built on it, so it cannot be voided
}

func summary(r d.Run, slips []d.Slip) RunSummary {
	out := RunSummary{Run: r, People: int32(len(slips))} //nolint:gosec // at most the staff of a school
	for _, s := range slips {
		out.Net += s.Net
		out.Tax += s.Tax
		out.Contributions += s.Employer.Sum() + s.Worker.Sum()
	}
	return out
}

// Runs lists every month, the latest first.
func (s *Service) Runs(ctx context.Context) ([]RunSummary, error) {
	if _, err := s.School.Caller(ctx, readRun); err != nil {
		return nil, err
	}
	var out []RunSummary
	err := s.Store.Runs(ctx, false, func(tx Runs) (e error) {
		out, e = tx.Totals(ctx)
		return e
	})
	return out, err
}

// Run opens one month. The read is recorded.
func (s *Service) Run(ctx context.Context, id value.ID) (RunView, error) {
	me, err := s.School.Caller(ctx, readRun)
	if err != nil {
		return RunView{}, err
	}
	out, err := s.view(ctx, me, id)
	if err != nil {
		return RunView{}, err
	}
	seen := make([]value.ID, len(out.Slips))
	for i, slip := range out.Slips {
		seen[i] = slip.Staff
	}
	return out, s.School.Seen(ctx, "getPayRun", "payroll.run", seen)
}

// view puts names, the month before and the journal beside the slips.
func (s *Service) view(ctx context.Context, me Person, id value.ID) (RunView, error) {
	var out RunView
	var slips []d.Slip
	before := map[value.ID]value.Rupiah{}
	err := s.Store.Runs(ctx, false, func(tx Runs) error {
		all, err := tx.Runs(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(r d.Run) bool { return r.ID == id })
		if i < 0 {
			return d.ErrNotFound
		}
		run := all[i]
		wanted := []value.ID{id}
		last := slices.IndexFunc(all, func(r d.Run) bool { return r.Closed() && r.Month.Before(run.Month) })
		if last >= 0 {
			wanted = append(wanted, all[last].ID)
		}
		found, err := tx.Slips(ctx, wanted...)
		if err != nil {
			return err
		}
		if last >= 0 {
			for _, old := range found[all[last].ID] {
				before[old.Staff] = old.Net
			}
		}
		slips = found[id]
		out.RunSummary = summary(run, slips)
		out.Followed = slices.ContainsFunc(all, func(r d.Run) bool { return r.State != d.Void && r.Month.After(run.Month) })
		return nil
	})
	if err != nil {
		return out, err
	}
	out.OwnRun = me.Account == out.CreatedBy || me.Account == out.SubmittedBy
	out.Journal = d.Journal(slips)
	return s.named(ctx, out, slips, before)
}

func (s *Service) named(ctx context.Context, out RunView, slips []d.Slip, before map[value.ID]value.Rupiah) (RunView, error) {
	staff := make([]value.ID, len(slips))
	for i, slip := range slips {
		staff[i] = slip.Staff
	}
	names, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return out, err
	}
	for _, slip := range slips {
		view := SlipView{Slip: slip, Name: names[slip.Staff]}
		if net, ok := before[slip.Staff]; ok {
			view.Before = &net
		}
		out.Slips = append(out.Slips, view)
	}
	slices.SortStableFunc(out.Slips, func(a, b SlipView) int { return strings.Compare(a.Name, b.Name) })
	if out.State != d.Draft {
		return out, nil
	}
	people, err := s.School.Colleagues(ctx, out.Month, d.LastDay(out.Month))
	for _, c := range people {
		if !slices.Contains(staff, c.ID) {
			out.Missing = append(out.Missing, c)
		}
	}
	return out, err
}

// Payroll of a month may begin at most this long before the month does, so that a holiday allowance can be ready in time.
const aheadDays = 31

// CreateRun opens a month and calculates a slip for everybody with a pay setup who worked here in it.
func (s *Service) CreateRun(ctx context.Context, key string, month value.Date) (RunView, bool, error) {
	me, err := s.School.Caller(ctx, writeRun)
	if err != nil {
		return RunView{}, false, err
	}
	if month.After(me.Today.AddDays(aheadDays)) {
		return RunView{}, false, d.ErrMonthRange
	}
	run := d.Run{ID: value.NewID(), Month: month, State: d.Draft, CreatedBy: me.Account, Version: 1}
	replay := false
	err = s.change(ctx, func(tx Runs) error {
		first, err := tx.RunOf(ctx, me.Account, key)
		if err == nil {
			if replay, run.ID = true, first.ID; first.Month != month {
				return d.ErrKeyReused
			}
			return nil
		}
		if !errors.Is(err, d.ErrNotFound) {
			return err
		}
		all, err := tx.Runs(ctx)
		if err != nil {
			return err
		}
		if err := d.Follows(month, slices.DeleteFunc(all, func(r d.Run) bool { return r.State == d.Void })); err != nil {
			return err
		}
		if err := tx.AddRun(ctx, run, key); err != nil {
			return err
		}
		if err := s.build(ctx, tx, run); err != nil {
			return err
		}
		return tx.Record(ctx, runChange("create", run))
	})
	if err != nil {
		return RunView{}, false, err
	}
	out, err := s.view(ctx, me, run.ID)
	return out, replay, err
}

func runChange(op string, r d.Run) Change {
	return Change{Action: "payroll.run." + op, Target: "payroll.run", ID: r.ID, Fields: map[string]any{"month": r.Month.String(), "status": r.State}}
}

// change runs one write about the runs of the unit, one at a time.
func (s *Service) change(ctx context.Context, fn func(Runs) error) error {
	return s.Store.Runs(ctx, true, func(tx Runs) error {
		if err := tx.Hold(ctx); err != nil {
			return err
		}
		return fn(tx)
	})
}

// build calculates every slip of a draft from the setups, the journal of lessons and the rates in force.
func (s *Service) build(ctx context.Context, tx Runs, run d.Run) error {
	last := d.LastDay(run.Month)
	people, err := s.School.Colleagues(ctx, run.Month, last)
	if err != nil {
		return err
	}
	lessons, err := s.School.Lessons(ctx, run.Month, last)
	if err != nil {
		return err
	}
	setups, err := tx.Setups(ctx, value.ID{})
	if err != nil {
		return err
	}
	components, err := tx.Components(ctx)
	if err != nil {
		return err
	}
	calc, err := calculator(ctx, tx, run, setups)
	if err != nil {
		return err
	}
	var slips []d.Slip
	for _, setup := range setups {
		if !slices.ContainsFunc(people, func(c Colleague) bool { return c.ID == setup.Staff }) {
			continue
		}
		lines, err := setup.Lines(components, lessons[setup.Staff])
		if err != nil {
			return err
		}
		slip, err := calc(d.Slip{Staff: setup.Staff, Terms: setup.Terms, Lines: lines})
		if err != nil {
			return err
		}
		slips = append(slips, slip)
	}
	return tx.PutSlips(ctx, run.ID, slips, true)
}

// calculator reads the rates and the earlier months once and calculates slips of a run with them.
func calculator(ctx context.Context, tx Runs, run d.Run, setups []d.Setup) (func(d.Slip) (d.Slip, error), error) {
	rates, err := tx.Rates(ctx, run.Month)
	if err != nil {
		return nil, err
	}
	before, err := tx.SoFar(ctx, run.Month)
	if err != nil {
		return nil, err
	}
	for _, s := range setups {
		if int(s.OpeningYear) == run.Month.MidnightUTC().Year() {
			before[s.Staff] = before[s.Staff].Add(s.Opening)
		}
	}
	return func(s d.Slip) (d.Slip, error) { return s.Calculate(run.Month, rates, before[s.Staff]) }, nil
}

// move changes one run at the version that was read.
func (s *Service) move(ctx context.Context, id value.ID, version int32, permission, op string, step func(Person, Runs, d.Run) (d.Run, error)) (RunView, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return RunView{}, err
	}
	err = s.change(ctx, func(tx Runs) error {
		old, err := tx.Run(ctx, id)
		if err != nil {
			return err
		}
		next, err := step(me, tx, old)
		if err != nil {
			return err
		}
		if err := atVersion(old.Version, version); err != nil {
			return err
		}
		next.Version = old.Version + 1
		if err := tx.SaveRun(ctx, next); err != nil {
			return err
		}
		return tx.Record(ctx, runChange(op, next))
	})
	if err != nil {
		return RunView{}, err
	}
	return s.view(ctx, me, id)
}

// Rebuild calculates a draft again from the setups. Changes made on slips are lost.
func (s *Service) Rebuild(ctx context.Context, id value.ID, version int32) (RunView, error) {
	return s.move(ctx, id, version, writeRun, "rebuild", func(_ Person, tx Runs, r d.Run) (d.Run, error) {
		if r.State != d.Draft {
			return r, d.ErrClosed
		}
		return r, s.build(ctx, tx, r)
	})
}

// LineForm is a component with what somebody typed: an amount, or lessons at a rate.
type LineForm struct {
	Component value.ID
	Lessons   int32
	Amount    value.Rupiah
}

// SaveSlip changes the lines of one slip of a draft and calculates it again.
func (s *Service) SaveSlip(ctx context.Context, id value.ID, version int32, staff value.ID, final bool, forms []LineForm) (RunView, error) {
	return s.move(ctx, id, version, writeRun, "adjust", func(_ Person, tx Runs, r d.Run) (d.Run, error) {
		if r.State != d.Draft {
			return r, d.ErrClosed
		}
		slips, err := tx.Slips(ctx, id)
		if err != nil {
			return r, err
		}
		i := slices.IndexFunc(slips[id], func(s d.Slip) bool { return s.Staff == staff })
		if i < 0 {
			return r, d.ErrNotFound
		}
		slip := slips[id][i]
		components, err := tx.Components(ctx)
		if err != nil {
			return r, err
		}
		slip.Final, slip.Lines = final, make([]d.Line, 0, len(forms))
		for _, f := range forms {
			c := slices.IndexFunc(components, func(c d.Component) bool { return c.ID == f.Component })
			if c < 0 {
				return r, &d.FieldError{Field: "body.lines", Message: "Komponen gaji tidak ditemukan"}
			}
			line, err := d.NewLine(components[c], f.Lessons, f.Amount)
			if err != nil {
				return r, err
			}
			slip.Lines = append(slip.Lines, line)
		}
		setup, err := tx.Setups(ctx, staff)
		if err != nil {
			return r, err
		}
		calc, err := calculator(ctx, tx, r, setup)
		if err != nil {
			return r, err
		}
		if slip, err = calc(slip); err != nil {
			return r, err
		}
		return r, tx.PutSlips(ctx, id, []d.Slip{slip}, false)
	})
}

// Submit hands a draft to the principal.
func (s *Service) Submit(ctx context.Context, id value.ID, version int32) (RunView, error) {
	return s.move(ctx, id, version, writeRun, "submit", func(me Person, tx Runs, r d.Run) (d.Run, error) {
		slips, err := tx.Slips(ctx, id)
		if err != nil {
			return r, err
		}
		return r.Submit(slips[id], me.Account)
	})
}

// Decide approves, returns or voids a run. A month that a later one was built on stays.
func (s *Service) Decide(ctx context.Context, id value.ID, version int32, to, note string) (RunView, error) {
	return s.move(ctx, id, version, approveRun, "decide", func(me Person, tx Runs, r d.Run) (d.Run, error) {
		next, err := r.Decide(to, note, me.Account)
		if err != nil || to != d.Void {
			return next, err
		}
		all, err := tx.Runs(ctx)
		if err == nil && slices.ContainsFunc(all, func(o d.Run) bool { return o.State != d.Void && o.Month.After(r.Month) }) {
			err = d.ErrMonthOrder
		}
		return next, err
	})
}

// Pay records that the money left, and opens the payslips.
func (s *Service) Pay(ctx context.Context, id value.ID, version int32, on value.Date) (RunView, error) {
	return s.move(ctx, id, version, writeRun, "pay", func(me Person, _ Runs, r d.Run) (d.Run, error) { return r.Pay(on, me.Today) })
}

// Mine reads the caller's own payslips, the latest first.
func (s *Service) Mine(ctx context.Context) ([]Payslip, error) {
	me, err := s.School.Caller(ctx, readOwn)
	if err != nil {
		return nil, err
	}
	if me.Staff == (value.ID{}) {
		return nil, d.ErrNoStaff
	}
	var out []Payslip
	err = s.Store.Runs(ctx, false, func(tx Runs) (e error) {
		out, e = tx.PaidSlips(ctx, me.Staff)
		return e
	})
	return out, err
}
