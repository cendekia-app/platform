package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// PolicyView is a policy as its reader sees it: the office sees every receipt, a school its own.
type PolicyView struct {
	d.Policy
	Schools map[value.ID]Unit
}

// PolicyPage is what a unit reads.
type PolicyPage struct {
	Items []PolicyView
	// Schools can receive a policy. Empty in a unit that is not the office.
	Schools []Unit
	Me      Person
}

func (g *Governance) policies(ctx context.Context, units map[value.ID]Unit) ([]PolicyView, error) {
	var out []PolicyView
	err := g.Records.Policies(ctx, false, func(tx Policies) error {
		rows, err := tx.Policies(ctx)
		for _, p := range rows {
			out = append(out, PolicyView{p, units})
		}
		return err
	})
	return out, err
}

// Policies lists the policies of the unit, the newest first.
func (g *Governance) Policies(ctx context.Context) (PolicyPage, error) {
	out := PolicyPage{Schools: []Unit{}}
	me, units, err := g.beside(ctx)
	if out.Me = me; err != nil {
		return out, err
	}
	out.Schools = schools(me, units)
	out.Items, err = g.policies(ctx, units)
	return out, err
}

func (g *Governance) beside(ctx context.Context) (Person, map[value.ID]Unit, error) {
	me, err := g.Callers.Caller(ctx)
	if err != nil {
		return me, nil, err
	}
	units, err := g.Units.OfFoundation(ctx)
	return me, units, err
}

// schools are the units that the office may write to.
func schools(me Person, units map[value.ID]Unit) []Unit {
	out := []Unit{}
	for id, u := range units {
		if me.Office && id != me.Unit {
			out = append(out, u)
		}
	}
	return out
}

// AddPolicy keeps a draft.
func (g *Governance) AddPolicy(ctx context.Context, key string, t d.PolicyText) (PolicyView, bool, error) {
	me, err := g.office(ctx)
	if err != nil {
		return PolicyView{}, false, err
	}
	if t, err = t.Clean(); err != nil {
		return PolicyView{}, false, err
	}
	p, fresh := d.Policy{ID: value.NewID(), Office: me.Unit, PolicyText: t, State: d.PolicyDraft, Version: 1}, false
	err = g.Records.Policies(ctx, true, func(tx Policies) error {
		id, added, err := tx.AddPolicy(ctx, p, key)
		if err != nil {
			return err
		}
		if fresh = added; added {
			return tx.Record(ctx, policyChange("create", p))
		}
		if p, err = tx.Policy(ctx, id); err == nil && p.PolicyText != t {
			err = d.ErrKeyReused
		}
		return err
	})
	return PolicyView{Policy: p}, !fresh, err
}

// changePolicy runs one step of the office on a policy at the version it read.
func (g *Governance) changePolicy(ctx context.Context, id value.ID, read int32, done string, step func(Policies, *d.Policy, Person, map[value.ID]Unit) error) (PolicyView, error) {
	me, units, err := g.beside(ctx)
	if err == nil && !me.Office {
		err = d.ErrNotOffice
	}
	if err != nil {
		return PolicyView{}, err
	}
	var p d.Policy
	err = g.Records.Policies(ctx, true, func(tx Policies) error {
		if p, err = tx.Policy(ctx, id); err != nil {
			return err
		}
		if err := atVersion(p.Version, read); err != nil {
			return err
		}
		if err := step(tx, &p, me, units); err != nil {
			return err
		}
		if err := tx.SavePolicy(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, policyChange(done, p))
	})
	return PolicyView{p, units}, err
}

func (g *Governance) ChangePolicy(ctx context.Context, id value.ID, read int32, t d.PolicyText) (PolicyView, error) {
	return g.changePolicy(ctx, id, read, "update", func(_ Policies, p *d.Policy, _ Person, _ map[value.ID]Unit) error { return p.Change(t) })
}

// IssuePolicy sends a draft to schools of the foundation.
func (g *Governance) IssuePolicy(ctx context.Context, id value.ID, read int32, to []value.ID) (PolicyView, error) {
	return g.changePolicy(ctx, id, read, "issue", func(tx Policies, p *d.Policy, me Person, units map[value.ID]Unit) error {
		for _, school := range to {
			if _, known := units[school]; !known || school == me.Unit {
				return &d.FieldError{Field: "body.schoolIds", Message: "Pilih lembaga di yayasan ini"}
			}
		}
		if err := p.Issue(to, me.Today); err != nil {
			return err
		}
		return tx.AddReceipts(ctx, *p)
	})
}

func (g *Governance) WithdrawPolicy(ctx context.Context, id value.ID, read int32, reason string) (PolicyView, error) {
	return g.changePolicy(ctx, id, read, "withdraw", func(_ Policies, p *d.Policy, _ Person, _ map[value.ID]Unit) error { return p.Withdraw(reason) })
}

// ConfirmPolicy records that the caller's school has read a policy. Doing it again changes nothing.
func (g *Governance) ConfirmPolicy(ctx context.Context, id value.ID, read int32) (PolicyView, error) {
	me, units, err := g.beside(ctx)
	if err != nil {
		return PolicyView{}, err
	}
	var p d.Policy
	err = g.Records.Policies(ctx, true, func(tx Policies) error {
		if p, err = tx.Policy(ctx, id); err != nil {
			return err
		}
		if err := atVersion(p.Version, read); err != nil {
			return err
		}
		first, err := p.Confirm(me.Unit, me.Today)
		if err != nil || !first {
			return err
		}
		if first, err = tx.Confirm(ctx, p.ID, me.Account, me.Today); err != nil || !first {
			return err
		}
		return tx.Record(ctx, policyChange("confirm", p))
	})
	return PolicyView{p, units}, err
}

func policyChange(done string, p d.Policy) Change {
	return Change{Action: "consolidation.policy." + done, Target: "consolidation.policy", ID: p.ID, Fields: map[string]any{"state": string(p.State)}}
}
