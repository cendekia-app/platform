package application

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// Submission is the idempotency key of a creation and the digest of what it asked for.
type Submission struct {
	Key    string
	Digest [32]byte
}

// ChangeFilter selects changes, newest first.
type ChangeFilter struct {
	Key, Status string
	After       *ChangeCursor
	Limit       int
}

// ChangeCursor is the last change of the previous page.
type ChangeCursor struct {
	CreatedAt string
	ID        value.ID
}

// PolicyStore is the port policies need from storage. Every method acts on the unit of ctx.
type PolicyStore interface {
	// InForce returns the approved change in force on day on, or nil when the default applies.
	InForce(ctx context.Context, key string, on value.Date) (*domain.Change, error)
	// InForceAll is InForce for several keys in one query. A key on its default is left out.
	InForceAll(ctx context.Context, keys []string, on value.Date) (map[string]domain.Change, error)
	// InForceBetween returns, oldest first, each key's change in force on first and every later one up to last.
	InForceBetween(ctx context.Context, keys []string, first, last value.Date) ([]domain.Change, error)
	Overview(ctx context.Context, today value.Date) (domain.Overview, error)
	Changes(ctx context.Context, f ChangeFilter) ([]domain.Change, error)
	Change(ctx context.Context, id value.ID) (domain.Change, error)
	// Create stores c, or returns the change first stored for the same submission. It fills c.Previous with the value
	// in force on c.EffectiveFrom when there is one, supersedes an approved change of the same date when c is
	// approved, and returns ErrDatePassed (before today), ErrChangePending or ErrKeyReused.
	Create(ctx context.Context, c domain.Change, s Submission, today value.Date) (domain.Change, error)
	// Decide applies decide to the locked change and stores the result in one transaction.
	Decide(ctx context.Context, id value.ID, d domain.Decision, decide func(domain.Change) (domain.Change, error)) (domain.Change, error)
}

// Policies reads the registry's values and changes them under maker-checker.
type Policies struct {
	Store    PolicyStore
	Clock    value.Clock
	registry []domain.PolicyDef
}

// NewPolicies takes a private copy of the sorted registry.
func NewPolicies(store PolicyStore, clock value.Clock, defs []domain.PolicyDef) *Policies {
	registry := make([]domain.PolicyDef, len(defs))
	for i, d := range defs {
		registry[i] = d.Clone()
	}
	return &Policies{Store: store, Clock: clock, registry: registry}
}

// Def returns the registered key.
func (p *Policies) Def(key string) (domain.PolicyDef, bool) {
	i, ok := slices.BinarySearchFunc(p.registry, key, func(d domain.PolicyDef, k string) int { return strings.Compare(d.Key, k) })
	if !ok {
		return domain.PolicyDef{}, false
	}
	return p.registry[i].Clone(), true
}

// Value returns the value of key in force on day on (FR-002).
func (p *Policies) Value(ctx context.Context, key string, on value.Date) (domain.PolicyDef, domain.Value, error) {
	d, ok := p.Def(key)
	if !ok {
		return d, domain.Value{}, fmt.Errorf("policy %q: %w", key, domain.ErrUnknownPolicy)
	}
	c, err := p.Store.InForce(ctx, key, on)
	if err != nil {
		return d, domain.Value{}, fmt.Errorf("policy %q: %w", key, err)
	}
	if c == nil {
		return d, d.Default, nil
	}
	return d, c.Value, nil
}

// Values returns the values in force on day on for keys.
func (p *Policies) Values(ctx context.Context, keys []string, on value.Date) (map[string]domain.Value, error) {
	out := make(map[string]domain.Value, len(keys))
	for _, key := range keys {
		d, ok := p.Def(key)
		if !ok {
			return nil, fmt.Errorf("policy %q: %w", key, domain.ErrUnknownPolicy)
		}
		out[key] = d.Default
	}
	changes, err := p.Store.InForceAll(ctx, keys, on)
	if err != nil {
		return nil, fmt.Errorf("policies: %w", err)
	}
	for key, c := range changes {
		out[key] = c.Value
	}
	return out, nil
}

// Dated holds the values in force from a day until the next one.
type Dated struct {
	From   value.Date
	Values map[string]domain.Value
}

// History returns the values of keys on day first, then one entry for each later day up to last on which one changes,
// oldest first, in one query.
func (p *Policies) History(ctx context.Context, keys []string, first, last value.Date) ([]Dated, error) {
	held := make(map[string]domain.Value, len(keys))
	for _, key := range keys {
		d, ok := p.Def(key)
		if !ok {
			return nil, fmt.Errorf("policy %q: %w", key, domain.ErrUnknownPolicy)
		}
		held[key] = d.Default
	}
	changes, err := p.Store.InForceBetween(ctx, keys, first, last)
	if err != nil {
		return nil, fmt.Errorf("policies: %w", err)
	}
	out := []Dated{{From: first, Values: held}}
	for _, c := range changes {
		if c.EffectiveFrom.After(out[len(out)-1].From) {
			out = append(out, Dated{From: c.EffectiveFrom, Values: maps.Clone(out[len(out)-1].Values)})
		}
		out[len(out)-1].Values[c.Key] = c.Value
	}
	return out, nil
}

// State is one listed key with what it holds today.
type State struct {
	Def                        domain.PolicyDef
	Current, Upcoming, Pending *domain.Change
}

// List returns up to limit listed keys after the given key.
func (p *Policies) List(ctx context.Context, module, key, after string, limit int) ([]State, error) {
	o, err := p.Store.Overview(ctx, value.Today(p.Clock))
	if err != nil {
		return nil, fmt.Errorf("list policies: %w", err)
	}
	pick := func(m map[string]domain.Change, key string) *domain.Change {
		if c, ok := m[key]; ok {
			return &c
		}
		return nil
	}
	var out []State
	for _, d := range p.registry {
		if d.Unlisted || d.Key <= after || module != "" && d.Module != module || key != "" && d.Key != key {
			continue
		}
		if len(out) == limit {
			break
		}
		out = append(out, State{Def: d.Clone(), Current: pick(o.Current, d.Key), Upcoming: pick(o.Upcoming, d.Key), Pending: pick(o.Pending, d.Key)})
	}
	return out, nil
}

// Proposal is what a person asks to change.
type Proposal struct {
	Key           string
	Value         domain.Value
	EffectiveFrom value.Date
	Reason        string
	Submission    Submission
}

// Propose stores a change: proposed when the key touches money, else approved by its proposer (FR-003, FR-004).
func (p *Policies) Propose(ctx context.Context, in Proposal) (domain.Change, error) {
	d, ok := p.Def(in.Key)
	if !ok {
		return domain.Change{}, domain.ErrUnknownPolicy
	}
	if err := d.Check(in.Value); err != nil {
		return domain.Change{}, err
	}
	now := p.Clock.Now()
	by := subject(ctx)
	c := domain.Change{
		ID: value.NewID(), Key: in.Key, Value: in.Value, Previous: &d.Default, EffectiveFrom: in.EffectiveFrom,
		Status: domain.Proposed, Reason: in.Reason, ProposedBy: by, CreatedAt: now, Version: 1,
	}
	if !d.Money {
		c.Status, c.DecidedBy, c.DecidedAt = domain.Approved, &by, &now
	}
	// The store checks the date after a replay, so a retry a day later still returns the first answer.
	out, err := p.Store.Create(ctx, c, in.Submission, value.Today(p.Clock))
	if err != nil {
		return domain.Change{}, fmt.Errorf("propose policy change: %w", err)
	}
	return out, nil
}

// Decide approves, rejects or withdraws a proposed change.
func (p *Policies) Decide(ctx context.Context, id value.ID, d domain.Decision, note *string) (domain.Change, error) {
	by := subject(ctx)
	out, err := p.Store.Decide(ctx, id, d, func(c domain.Change) (domain.Change, error) {
		return c.Decide(d, by, note, p.Clock.Now(), value.Today(p.Clock))
	})
	if err != nil {
		return domain.Change{}, fmt.Errorf("%s policy change: %w", d, err)
	}
	return out, nil
}

// subject is the signed-in account; the permission check has already refused a request without one.
func subject(ctx context.Context) string {
	s, _ := tenancy.From(ctx)
	return s.Subject
}
