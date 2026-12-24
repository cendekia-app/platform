package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// RolloverStore keeps a unit's move to the next school year.
type RolloverStore interface {
	Rollovers(ctx context.Context) ([]domain.RolloverPlan, error)
	// Run gives fn one transaction. A write also holds the unit's roster lock, so classes and placements stand still.
	Run(ctx context.Context, write bool, fn func(RolloverTx) error) error
}

// RolloverTx is the store inside RolloverStore.Run.
type RolloverTx interface {
	SchoolYearWriter
	Rollover(ctx context.Context, id value.ID) (domain.Rollover, error)
	CopyClass(ctx context.Context, g domain.ClassGroup) error
	// Create stores the plan with its proposals; ErrRolloverExists when the year has one.
	Create(ctx context.Context, p domain.RolloverPlan) error
	Decide(ctx context.Context, plan value.ID, decisions []domain.RolloverDecision) error
	// Save stores the plan if its version is still previous, and records action in the audit log.
	Save(ctx context.Context, p domain.RolloverPlan, previous int32, action string) error
	// Money asks the finance owner what graduates and continuing pupils still have open.
	Money(ctx context.Context, r domain.Rollover) ([]domain.RolloverCheck, error)
	// Graduate ends a pupil's time in the unit and their placements in the source year.
	Graduate(ctx context.Context, graduates []domain.RolloverDecision) error
	Place(ctx context.Context, semester domain.Semester, staying []domain.RolloverDecision) error
	// Unplaced lists the active pupils who finish semester from in a class and have no place in semester to.
	Unplaced(ctx context.Context, from, to domain.Semester) ([]domain.RolloverDecision, error)
}

// Rollovers prepares and opens the next school year (0028).
type Rollovers struct {
	Store RolloverStore
	Staff StaffDirectory
	Clock value.Clock
}

// Board is a plan with its open checks.
type Board struct {
	domain.Rollover
	Checks []domain.RolloverCheck
	// Stale means the plan was submitted and no longer matches what was agreed.
	Stale bool
}

// List returns the unit's plans, newest first.
func (u *Rollovers) List(ctx context.Context) ([]domain.RolloverPlan, error) {
	return u.Store.Rollovers(ctx)
}

// Get reads a plan and judges it as it stands now.
func (u *Rollovers) Get(ctx context.Context, id value.ID) (Board, error) {
	var b Board
	err := u.Store.Run(ctx, false, func(tx RolloverTx) error {
		var err error
		b, err = u.board(ctx, tx, id)
		return err
	})
	return b, err
}

func (u *Rollovers) board(ctx context.Context, tx RolloverTx, id value.ID) (Board, error) {
	r, err := tx.Rollover(ctx, id)
	b := Board{Rollover: r}
	if err != nil || r.Status == "locked" {
		return b, err
	}
	unavailable := map[value.ID]bool{}
	for _, staff := range r.Teachers() {
		if u.Staff == nil {
			return b, ErrUnavailable
		}
		switch err := u.Staff.StaffAssignable(ctx, staff, r.TargetYear.Period.Start); {
		case errors.Is(err, people.ErrNotFound):
			unavailable[staff] = true
		case err != nil:
			return b, fmt.Errorf("check homeroom teacher: %w", err)
		}
	}
	money, err := tx.Money(ctx, r)
	if err != nil {
		return b, err
	}
	b.Checks = append(r.Checks(unavailable), money...)
	if r.Status == "submitted" {
		now, err := r.Fingerprint()
		if err != nil {
			return b, err
		}
		b.Stale = !bytes.Equal(now, r.Digest)
	}
	return b, nil
}

// Create starts the plan for the active year: the next year, its classes and a proposal per pupil (FR-001, FR-002).
func (u *Rollovers) Create(ctx context.Context, source value.ID, editor string) (Board, error) {
	var b Board
	err := u.Store.Run(ctx, true, func(tx RolloverTx) error {
		years, err := tx.Years(ctx)
		if err != nil {
			return err
		}
		from, err := find(years, source)
		if err != nil {
			return err
		}
		if from.Status != domain.Active {
			return domain.ErrRolloverYear
		}
		to, err := nextYear(ctx, tx, years, from)
		if err != nil {
			return err
		}
		plan := domain.RolloverPlan{
			ID: value.NewID(), Source: from.ID, Target: to.ID, Status: "draft",
			Editor: editor, CreatedAt: u.Clock.Now(), Version: 1,
		}
		if err := tx.Create(ctx, plan); err != nil {
			return err
		}
		r, err := tx.Rollover(ctx, plan.ID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(r.Classes, func(g domain.ClassGroup) bool { return g.SchoolYearID == to.ID }) {
			for _, g := range r.SourceClasses() {
				if err := tx.CopyClass(ctx, domain.CopyClass(g, from, to)); err != nil {
					return err
				}
			}
			if r, err = tx.Rollover(ctx, plan.ID); err != nil {
				return err
			}
		}
		if err := tx.Decide(ctx, plan.ID, r.Propose()); err != nil {
			return err
		}
		b, err = u.board(ctx, tx, plan.ID)
		return err
	})
	return b, err
}

func nextYear(ctx context.Context, tx RolloverTx, years []domain.SchoolYear, from domain.SchoolYear) (domain.SchoolYear, error) {
	start := from.Period.End.AddDays(1)
	for _, y := range years {
		if y.Period.Start == start && y.Status == domain.Planned {
			return y, nil
		}
	}
	to, err := domain.NextSchoolYear(from)
	if err != nil {
		return to, err
	}
	if domain.CheckNoOverlap(to, years) != nil {
		return to, domain.ErrRolloverYear
	}
	return to, tx.Insert(ctx, to)
}

// Decision is one instruction for a class or for chosen pupils.
type Decision struct {
	Class    *value.ID
	Students []value.ID
	domain.RolloverDecision
}

// Decide records a decision and puts a submitted plan back in draft (FR-003, FR-006).
func (u *Rollovers) Decide(ctx context.Context, id value.ID, version int32, d Decision, editor string) (Board, error) {
	return u.change(ctx, id, version, "decide", func(tx RolloverTx, b *Board) error {
		decisions, err := b.Decide(d.Students, d.Class, d.RolloverDecision, value.Today(u.Clock))
		if err != nil {
			return err
		}
		b.Status, b.Editor = "draft", editor
		return tx.Decide(ctx, id, decisions)
	})
}

// Submit asks the principal to open the year (FR-005).
func (u *Rollovers) Submit(ctx context.Context, id value.ID, version int32, editor string) (Board, error) {
	return u.change(ctx, id, version, "submit", func(_ RolloverTx, b *Board) error {
		if domain.Blocked(b.Checks, true) {
			return domain.ErrRolloverBlocked
		}
		digest, err := b.Fingerprint()
		if err != nil {
			return err
		}
		b.Status, b.Submitter, b.Digest = "submitted", editor, digest
		if b.Submitted == nil {
			b.Submitted = new(u.Clock.Now())
		}
		return nil
	})
}

// Return hands a submitted plan back to the operator with its decisions (FR-006).
func (u *Rollovers) Return(ctx context.Context, id value.ID, version int32) (Board, error) {
	return u.change(ctx, id, version, "return", func(_ RolloverTx, b *Board) error {
		if b.Status != "submitted" {
			return domain.ErrRolloverNotSubmitted
		}
		b.Status = "draft"
		return nil
	})
}

// Approval is what the principal confirms when opening the year.
type Approval struct {
	Reference    string
	Acknowledged bool
	Subject      string
}

// Open closes the source year and opens the next in one transaction (FR-007).
func (u *Rollovers) Open(ctx context.Context, id value.ID, version int32, a Approval) (Board, error) {
	return u.change(ctx, id, version, "lock", func(tx RolloverTx, b *Board) error {
		now := u.Clock.Now()
		switch {
		case b.Status != "submitted":
			return domain.ErrRolloverNotSubmitted
		case a.Subject == b.Editor || a.Subject == b.Submitter:
			return domain.ErrRolloverSamePerson
		case b.Stale:
			return domain.ErrRolloverStale
		case now.Before(b.OpensAt()):
			return domain.ErrRolloverEarly
		case domain.Blocked(b.Checks, a.Acknowledged):
			return domain.ErrRolloverBlocked
		}
		graduates, staying := b.Leaving()
		if err := tx.Graduate(ctx, graduates); err != nil {
			return err
		}
		from, to := b.SourceYear, b.TargetYear
		from.Status, to.Status = domain.Closed, domain.Active
		from.Version++
		to.Version++
		if err := tx.UpdateYear(ctx, from, from.Version-1); err != nil {
			return err
		}
		if err := tx.UpdateYear(ctx, to, to.Version-1); err != nil {
			return err
		}
		if err := tx.Place(ctx, to.Semesters[0], staying); err != nil {
			return err
		}
		b.Status, b.LockedAt, b.Approval = "locked", &now, a.Reference
		return nil
	})
}

func (u *Rollovers) change(ctx context.Context, id value.ID, version int32, action string, apply func(RolloverTx, *Board) error) (Board, error) {
	var b Board
	err := u.Store.Run(ctx, true, func(tx RolloverTx) error {
		var err error
		if b, err = u.board(ctx, tx, id); err != nil {
			return err
		}
		if b.Version != version {
			return domain.ErrVersionMismatch
		}
		if b.Status == "locked" {
			return domain.ErrRolloverLocked
		}
		if err := apply(tx, &b); err != nil {
			return err
		}
		b.Version++
		if err := tx.Save(ctx, b.RolloverPlan, version, action); err != nil {
			return err
		}
		b, err = u.board(ctx, tx, id)
		return err
	})
	return b, err
}

// ContinueSemester places everyone who finished semester 1 in the same class for semester 2 (FR-010). Repeating it adds
// only pupils who are still missing.
func (u *Rollovers) ContinueSemester(ctx context.Context, semester value.ID) (int, error) {
	placed := 0
	err := u.Store.Run(ctx, true, func(tx RolloverTx) error {
		years, err := tx.Years(ctx)
		if err != nil {
			return err
		}
		for _, y := range years {
			if !slices.ContainsFunc(y.Semesters[:], func(s domain.Semester) bool { return s.ID == semester }) {
				continue
			}
			if err := y.Continuable(semester, value.Today(u.Clock)); err != nil {
				return err
			}
			missing, err := tx.Unplaced(ctx, y.Semesters[0], y.Semesters[1])
			if err != nil {
				return err
			}
			placed = len(missing)
			return tx.Place(ctx, y.Semesters[1], missing)
		}
		return domain.ErrNotFound
	})
	return placed, err
}
