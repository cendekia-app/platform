package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// Person is the signed-in caller and the unit they act in.
type Person struct {
	Account, Unit value.ID
	Office        bool // the unit is the office of its foundation
	Today         value.Date
}

// Callers tells who calls, or d.ErrOff when the unit does not take part.
type Callers interface {
	Caller(ctx context.Context) (Person, error)
	// Shares tells whether a unit takes part. A foundation read asks it for each unit.
	Shares(ctx context.Context, unit value.ID) (bool, error)
}

// Neighbours names the units of the caller's foundation and says which one is the office.
type Neighbours interface {
	OfFoundation(ctx context.Context) (map[value.ID]Unit, error)
}

// Change is one audited write. It never carries a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Trail records a write in the same transaction.
type Trail interface {
	Record(ctx context.Context, c Change) error
}

// Profiles is a transaction on the profile of the foundation.
type Profiles interface {
	Trail
	// Profile is at version 0 before the first save.
	Profile(ctx context.Context) (d.Profile, error)
	SaveProfile(ctx context.Context, p d.Profile) error
}

// Policies is a transaction on policies. A school finds those that went to it, with its own receipt alone.
type Policies interface {
	Trail
	Policies(ctx context.Context) ([]d.Policy, error)
	Policy(ctx context.Context, id value.ID) (d.Policy, error)
	// AddPolicy keeps one policy for a key and returns the ID that holds it.
	AddPolicy(ctx context.Context, p d.Policy, key string) (value.ID, bool, error)
	SavePolicy(ctx context.Context, p d.Policy) error
	AddReceipts(ctx context.Context, p d.Policy) error
	// Confirm tells whether this call recorded it. Another one may have been first.
	Confirm(ctx context.Context, policy, account value.ID, on value.Date) (bool, error)
}

// Audits is a transaction on audits and their findings. A school finds its own, without drafts.
type Audits interface {
	Trail
	Audits(ctx context.Context) ([]d.Audit, error)
	Audit(ctx context.Context, id value.ID) (d.Audit, error)
	// HoldAudit reads an audit for the office and lets nobody else write to it until the transaction ends.
	HoldAudit(ctx context.Context, id value.ID) (d.Audit, error)
	AddAudit(ctx context.Context, a d.Audit, key string) (value.ID, bool, error)
	SaveAudit(ctx context.Context, a d.Audit) error
	Findings(ctx context.Context, audits ...value.ID) ([]d.Finding, error)
	Finding(ctx context.Context, id value.ID) (d.Finding, error)
	AddFinding(ctx context.Context, f d.Finding, key string) (value.ID, bool, error)
	SaveFinding(ctx context.Context, f d.Finding) error
}

// Records opens a transaction under the caller's unit.
type Records interface {
	Profiles(ctx context.Context, write bool, fn func(Profiles) error) error
	Policies(ctx context.Context, write bool, fn func(Policies) error) error
	Audits(ctx context.Context, write bool, fn func(Audits) error) error
}

// Governance is what the office of a foundation and its schools do with each other.
type Governance struct {
	Clock   value.Clock
	Callers Callers
	Units   Neighbours
	Records Records
}

// office is the caller, who must act in the office.
func (g *Governance) office(ctx context.Context) (Person, error) {
	me, err := g.Callers.Caller(ctx)
	if err == nil && !me.Office {
		err = d.ErrNotOffice
	}
	return me, err
}

func atVersion(current, read int32) error {
	if current != read {
		return &d.VersionError{Current: current}
	}
	return nil
}

// Board is what the board of a foundation reads about its governance.
type Board struct {
	Today    value.Date
	Profile  *d.Profile // nil until the office wrote one
	Policies []PolicyView
	Audits   []AuditView
}

// Board reads the office of the foundation, without drafts and without schools that the caller may not read.
func (g *Governance) Board(ctx context.Context) (Board, error) {
	today := value.Today(g.Clock)
	out := Board{Today: today, Policies: []PolicyView{}, Audits: []AuditView{}}
	units, err := g.Units.OfFoundation(ctx)
	if err != nil {
		return out, err
	}
	scope, _ := tenancy.From(ctx)
	hidden := func(school value.ID) bool { return !slices.Contains(scope.Units, school) }
	err = tenancy.EachUnit(ctx, func(ctx context.Context, id value.ID) error {
		if units[id].Level != officeLevel {
			return nil
		}
		if shares, err := g.Callers.Shares(ctx, id); err != nil || !shares {
			return err
		}
		if err := g.Records.Profiles(ctx, false, func(tx Profiles) error {
			p, err := tx.Profile(ctx)
			if err == nil && p.Version > 0 {
				out.Profile = &p
			}
			return err
		}); err != nil {
			return err
		}
		policies, err := g.policies(ctx, units)
		if err != nil {
			return err
		}
		for _, p := range policies {
			p.Receipts = slices.DeleteFunc(p.Receipts, func(r d.Receipt) bool { return hidden(r.School) })
			if p.IssuedOn != nil && len(p.Receipts) > 0 {
				out.Policies = append(out.Policies, p)
			}
		}
		audits, err := g.audits(ctx, units, today)
		if err != nil {
			return err
		}
		for _, a := range audits {
			if a.Findings = sent(a.Findings); !hidden(a.AuditText.School) {
				out.Audits = append(out.Audits, a)
			}
		}
		return nil
	})
	return out, err
}

const officeLevel = "office"
