// Package application keeps employment records and contracts, and runs leave from request to decision.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Permissions the service checks for reach.
const (
	readEmployees  = "hr.employee.read"
	writeEmployees = "hr.employee.update"
	readLeave      = "hr.leave.read"
	askLeave       = "hr.leave.create"
	approveLeave   = "hr.leave.approve"
	writeRules     = "hr.leave_rule.update"
)

// Person is the signed-in caller.
type Person struct {
	roster.Caller
	Account value.ID
	Today   value.Date
}

// Colleague is a member of staff who works in the unit.
type Colleague struct {
	ID        value.ID
	Name      string
	Positions []string
}

// School is what HR asks of the modules that own people and the calendar.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use HR here.
	Caller(ctx context.Context, permission string) (Person, error)
	// Colleagues lists who works in the unit on a day, by name.
	Colleagues(ctx context.Context, on value.Date) ([]Colleague, error)
	// StaffNames leaves out who has no record in the unit.
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// OpenDays counts the days on which the school is open. Known is false until its calendar is confirmed.
	OpenDays(ctx context.Context, first, last value.Date) (days int32, known bool, err error)
	// Seen records that the caller read these people's records.
	Seen(ctx context.Context, operation, target string, staff []value.ID) error
}

// Change is one audited write. It never carries a name, a number, a reason or a note.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Trail interface {
	Record(ctx context.Context, c Change) error
}

type Files interface {
	Credentials(context.Context, value.ID, value.ID) ([]d.Credential, error)
	SaveCredential(context.Context, d.Credential) error
	Trail
	// Employments and Papers read one person, or the whole unit for a zero ID.
	Employments(ctx context.Context, staff value.ID) ([]d.Employment, error)
	Papers(ctx context.Context, staff value.ID) ([]d.Paper, error)
	SaveEmployment(ctx context.Context, e d.Employment, by value.ID) error
	Paper(ctx context.Context, id value.ID) (d.Paper, error)
	// Hold makes other writes about this person wait until the transaction ends.
	Hold(ctx context.Context, staff value.ID) error
	// AddPaper returns the ID the key was used for first, and whether this request added it.
	AddPaper(ctx context.Context, p d.Paper, by value.ID, key string) (value.ID, bool, error)
	SavePaper(ctx context.Context, p d.Paper) error
}

// LeaveFilter selects requests, the latest first.
type LeaveFilter struct {
	Staff  value.ID // zero for everybody
	State  string   // empty for all
	Before value.ID
	Limit  int
}

type Leaves interface {
	Trail
	Hold(ctx context.Context, staff value.ID) error
	Rules(ctx context.Context, lock bool) (d.LeaveRules, error)
	SaveRules(ctx context.Context, r d.LeaveRules) error
	Employments(ctx context.Context, staff value.ID) ([]d.Employment, error)
	Leaves(ctx context.Context, f LeaveFilter) ([]d.Leave, error)
	// LeavesOf reads what one person asked for that ends on or after a day, the latest first.
	LeavesOf(ctx context.Context, staff value.ID, since value.Date) ([]d.Leave, error)
	Leave(ctx context.Context, id value.ID, lock bool) (d.Leave, error)
	// LeaveOf finds what a key added before, or ErrNotFound.
	LeaveOf(ctx context.Context, by value.ID, key string) (d.Leave, error)
	AddLeave(ctx context.Context, l d.Leave, key string) error
	SaveLeave(ctx context.Context, l d.Leave) error
}

// Store opens one transaction in the caller's unit. A write needs the audit trail.
type Store interface {
	Files(ctx context.Context, write bool, fn func(Files) error) error
	Leaves(ctx context.Context, write bool, fn func(Leaves) error) error
}

type Service struct {
	Vault  Vault
	School School
	Store  Store
}

// atVersion refuses a write from an old version.
func atVersion(current, read int32) error {
	if current != read {
		return &d.VersionError{Current: current}
	}
	return nil
}

// colleague returns ErrNotFound for somebody who does not work in the unit today.
func (s *Service) colleague(ctx context.Context, me Person, staff value.ID) (Colleague, error) {
	all, err := s.School.Colleagues(ctx, me.Today)
	if err != nil {
		return Colleague{}, err
	}
	for _, c := range all {
		if c.ID == staff {
			return c, nil
		}
	}
	return Colleague{}, d.ErrNotFound
}
