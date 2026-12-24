package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// FamilyLink says that an account is a guardian in one unit.
type FamilyLink struct{ Unit, Foundation, Guardian value.ID }

// FamilyChild is what a guardian needs to choose a child.
type FamilyChild struct {
	ID        value.ID
	Name      string
	UnitID    value.ID
	UnitName  string
	ClassName string // empty while the child is in no class
}

// ChildGuardian is one child and one of its guardians.
type ChildGuardian struct{ Child, Guardian value.ID }

// FamilySource joins auth, people, privacy, roster, org and the rollout flag. Every method except Links works in the
// unit scope of ctx, which is the caller's own link and never a request header.
type FamilySource interface {
	// Links lists the units where an active account is linked to a guardian.
	Links(ctx context.Context, account value.ID) ([]FamilyLink, error)
	// Linked returns which of guardians are linked to an account in the unit.
	Linked(ctx context.Context, guardians []value.ID) ([]value.ID, error)
	// PortalOn reports whether the unit lets families in.
	PortalOn(ctx context.Context, unit value.ID) (bool, error)
	// MaySee reports whether guardian holds verified authority over child today and agreed to see the child's data here.
	MaySee(ctx context.Context, child, guardian value.ID) (bool, error)
	// ClassOf returns the class of child today, zero while there is none.
	ClassOf(ctx context.Context, child value.ID) (value.ID, error)
	// Children lists the children guardian may see.
	Children(ctx context.Context, guardian value.ID) ([]FamilyChild, error)
}

// Families decides what a guardian may see (spec 0036). It remembers nothing: a decision is good for one request.
type Families struct{ Source FamilySource }

func (f *Families) links(ctx context.Context, subject string) ([]FamilyLink, error) {
	account, err := value.ParseID(subject)
	if err != nil || f.Source == nil || tenancy.IsConsoleIdentity(ctx) {
		return nil, tenancy.ErrForbidden
	}
	links, err := f.Source.Links(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("read family links: %w", err)
	}
	open := links[:0]
	for _, l := range links {
		on, err := f.Source.PortalOn(ctx, l.Unit)
		if err != nil {
			return nil, fmt.Errorf("check family portal: %w", err)
		}
		if on {
			open = append(open, l)
		}
	}
	return open, nil
}

// scope is where the decision about l is made. It is the unit's own scope, not a read-only one, because a guardian's
// authority is hidden from people who may only read (0007). Only FamilySource sees it, never a handler.
func (l FamilyLink) scope(ctx context.Context, subject string) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Subject: subject, Unit: l.Unit, Foundation: l.Foundation, Write: true})
}

// ResolveChild implements tenancy.FamilyResolver.
func (f *Families) ResolveChild(ctx context.Context, subject string, child value.ID) (tenancy.Scope, error) {
	links, err := f.links(ctx, subject)
	if err != nil {
		return tenancy.Scope{}, err
	}
	for _, l := range links {
		inUnit := l.scope(ctx, subject)
		ok, err := f.Source.MaySee(inUnit, child, l.Guardian)
		if err != nil {
			return tenancy.Scope{}, fmt.Errorf("check child access: %w", err)
		}
		if !ok {
			continue
		}
		class, err := f.Source.ClassOf(inUnit, child)
		if err != nil {
			return tenancy.Scope{}, fmt.Errorf("find the child's class: %w", err)
		}
		return tenancy.Scope{Subject: subject, Unit: l.Unit, Foundation: l.Foundation, Child: child, ChildClass: class, Guardian: l.Guardian, Write: true}, nil
	}
	return tenancy.Scope{}, tenancy.ErrForbidden
}

// MyChildren lists every child the caller may see, unit by unit.
func (f *Families) MyChildren(ctx context.Context) ([]FamilyChild, error) {
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return nil, tenancy.ErrForbidden
	}
	links, err := f.links(ctx, subject)
	if errors.Is(err, tenancy.ErrForbidden) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []FamilyChild
	for _, l := range links {
		children, err := f.Source.Children(l.scope(ctx, subject), l.Guardian)
		if err != nil {
			return nil, fmt.Errorf("list children: %w", err)
		}
		out = append(out, children...)
	}
	return out, nil
}

// Visible lists the children a guardian of the scoped unit could see once linked. An operator's check before inviting.
func (f *Families) Visible(ctx context.Context, guardian value.ID) ([]FamilyChild, error) {
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) || s.Family() || f.Source == nil {
		return nil, tenancy.ErrForbidden
	}
	on, err := f.Source.PortalOn(ctx, s.Unit)
	if err != nil || !on {
		return nil, err
	}
	return f.Source.Children(ctx, guardian)
}

// Reachable returns the pairs whose guardian sees the child in the portal now, for a staff member of the scoped unit
// who is about to write to them (0037 FR-002).
func (f *Families) Reachable(ctx context.Context, pairs []ChildGuardian) ([]ChildGuardian, error) {
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) || s.Family() || f.Source == nil {
		return nil, tenancy.ErrForbidden
	}
	on, err := f.Source.PortalOn(ctx, s.Unit)
	if err != nil || !on {
		return nil, err
	}
	guardians := make([]value.ID, len(pairs))
	for i, p := range pairs {
		guardians[i] = p.Guardian
	}
	linked, err := f.Source.Linked(ctx, guardians)
	if err != nil {
		return nil, fmt.Errorf("find guardian accounts: %w", err)
	}
	var out []ChildGuardian
	for _, p := range pairs {
		if !slices.Contains(linked, p.Guardian) {
			continue
		}
		ok, err := f.Source.MaySee(ctx, p.Child, p.Guardian)
		if err != nil {
			return nil, fmt.Errorf("check child access: %w", err)
		}
		if ok {
			out = append(out, p)
		}
	}
	return out, nil
}

var _ tenancy.FamilyResolver = (*Families)(nil)
