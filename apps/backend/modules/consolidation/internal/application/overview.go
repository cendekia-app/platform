// Package application puts the figures of a foundation's units side by side. It keeps nothing itself.
package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrUnavailable means that a module the figures come from did not start.
var ErrUnavailable = errors.New("consolidation: source unavailable")

// Unit is a school or office of the foundation.
type Unit struct {
	ID          value.ID
	Name, Level string
}

// People counts pupils who study now and staff with a position today.
type People struct{ Pupils, Staff int64 }

// Attendance is the last day with a register.
type Attendance struct {
	Day              value.Date
	Present, Counted int64
}

// Fees are what families were billed and paid this month, and all they still owe.
type Fees struct{ Billed, Received, Unpaid value.Rupiah }

// Posted is what finance posted from one source to one kind of account. A debit is positive. Before marks days before the month.
type Posted struct {
	Kind   ledger.Kind
	Source ledger.Source
	Amount value.Rupiah
	Before bool
}

// School answers for the unit the request reads.
type School interface {
	// Shown tells whether the unit is in its foundation's view.
	Shown(ctx context.Context, unit value.ID) (bool, error)
	People(ctx context.Context) (People, error)
	// Attendance is nil without a register in the last two weeks.
	Attendance(ctx context.Context, today value.Date) (*Attendance, error)
	Posted(ctx context.Context, month, today value.Date) ([]Posted, error)
	// UnlockedSince is the first day before today whose cash nobody closed, or nil.
	UnlockedSince(ctx context.Context, today value.Date) (*value.Date, error)
}

// Directory names the units a foundation request may read.
type Directory interface {
	Readable(ctx context.Context) (map[value.ID]Unit, error)
}

// Pulse is one unit on the overview. A figure is nil when the unit does not use the part it comes from.
type Pulse struct {
	Unit
	People
	Attendance    *Attendance
	Savings       *value.Rupiah
	Fees          *Fees
	UnlockedSince *value.Date
}

// Overview is every unit of a foundation today.
type Overview struct {
	Today, Month value.Date
	Units        []Pulse
}

// Service reads the view of a foundation.
type Service struct {
	Clock     value.Clock
	Directory Directory
	School    School
}

// Overview reads one unit after the other, each under the scope of that unit alone (0054 BR-002).
func (s *Service) Overview(ctx context.Context) (Overview, error) {
	today := value.Today(s.Clock)
	out := Overview{Today: today, Month: today.AddDays(1 - today.MidnightUTC().Day()), Units: []Pulse{}}
	names, err := s.Directory.Readable(ctx)
	if err != nil {
		return out, err
	}
	err = tenancy.EachUnit(ctx, func(ctx context.Context, id value.ID) error {
		shown, err := s.School.Shown(ctx, id)
		if err != nil || !shown {
			return err
		}
		p, err := s.pulse(ctx, names[id], out.Month, today)
		out.Units = append(out.Units, p)
		return err
	})
	slices.SortFunc(out.Units, func(a, b Pulse) int { return strings.Compare(a.Name, b.Name) })
	return out, err
}

func (s *Service) pulse(ctx context.Context, unit Unit, month, today value.Date) (Pulse, error) {
	p := Pulse{Unit: unit}
	var err error
	if p.People, err = s.School.People(ctx); err != nil {
		return p, err
	}
	if p.Attendance, err = s.School.Attendance(ctx, today); err != nil {
		return p, err
	}
	rows, err := s.School.Posted(ctx, month, today)
	if err != nil {
		return p, err
	}
	p.Savings, p.Fees = Money(rows)
	p.UnlockedSince, err = s.School.UnlockedSince(ctx, today)
	return p, err
}

// Money reads savings and fees out of finance's postings. Each is nil when finance never posted to it.
func Money(rows []Posted) (*value.Rupiah, *Fees) {
	var savings value.Rupiah
	var fees Fees
	saves, bills := false, false
	for _, r := range rows {
		switch {
		case r.Kind == ledger.KindStudentSavings:
			saves = true
			savings -= r.Amount
		case r.Kind == ledger.KindFeeReceivable:
			bills = true
			fees.Unpaid += r.Amount
			if r.Source == ledger.SourceFeePayment && !r.Before {
				fees.Received -= r.Amount
			}
		case r.Kind == ledger.KindFeeIncome && !r.Before:
			fees.Billed -= r.Amount
		}
	}
	return present(saves, savings), present(bills, fees)
}

func present[T any](known bool, v T) *T {
	if !known {
		return nil
	}
	return &v
}
