package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// ErrNoStudent is a student who is not in the scoped unit.
var ErrNoStudent = errors.New("access: no such student")

// errNoSource means the application was built without the modules that know the families. Nobody was refused.
var errNoSource = errors.New("access: no module supplies family facts")

// FamilyLink says that an account is a guardian or a student in one unit. Exactly one of Guardian and Student is set.
type FamilyLink struct{ Unit, Foundation, Guardian, Student value.ID }

// StudentFacts decide whether a student may sign in as themself.
type StudentFacts struct {
	Active      bool // a student of the unit today
	Born, Today value.Date
	// Consented says that a guardian with authority verified today agreed to the account.
	Consented bool
}

// FamilyChild is what a guardian needs to choose a child.
type FamilyChild struct {
	ID        value.ID
	Name      string
	UnitID    value.ID
	UnitName  string
	ClassName string // empty while the child is in no class
	Self      bool   // the caller is this child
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
	// StudentsOn reports whether the unit gives students an account of their own.
	StudentsOn(ctx context.Context, unit value.ID) (bool, error)
	// Student answers ErrNoStudent for a student who is not in the unit.
	Student(ctx context.Context, student value.ID) (StudentFacts, error)
	// Card describes one student of the unit.
	Card(ctx context.Context, student value.ID) (FamilyChild, error)
}

// Families decides what a guardian (0036) or a student (0038) may see. It remembers nothing: a decision is good for one request.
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
		on, err := f.open(ctx, l)
		if err != nil {
			return nil, fmt.Errorf("check family portal: %w", err)
		}
		if on {
			open = append(open, l)
		}
	}
	return open, nil
}

func (f *Families) open(ctx context.Context, l FamilyLink) (bool, error) {
	if l.Student != (value.ID{}) {
		return f.Source.StudentsOn(ctx, l.Unit)
	}
	return f.Source.PortalOn(ctx, l.Unit)
}

// maySee decides for the child of one request. A student sees nobody but themself.
func (f *Families) maySee(ctx context.Context, l FamilyLink, child value.ID) (bool, error) {
	if l.Student == (value.ID{}) {
		return f.Source.MaySee(ctx, child, l.Guardian)
	}
	if child != l.Student {
		return false, nil
	}
	standing, err := f.standing(ctx, l.Student)
	if errors.Is(err, ErrNoStudent) {
		return false, nil
	}
	return standing == domain.StudentReady, err
}

func (f *Families) standing(ctx context.Context, student value.ID) (domain.StudentStanding, error) {
	facts, err := f.Source.Student(ctx, student)
	if err != nil {
		return "", err
	}
	return domain.StandingOf(facts.Active, facts.Consented, facts.Born, facts.Today), nil
}

// StudentStanding says whether a student of the scoped unit may have an account now, or what is in the way (0038
// FR-005). It is the operator's view of the same decision every request of the student takes.
func (f *Families) StudentStanding(ctx context.Context, student value.ID) (domain.StudentStanding, error) {
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) || s.Family() {
		return "", tenancy.ErrForbidden
	}
	if f.Source == nil {
		return "", errNoSource
	}
	standing, err := f.standing(ctx, student)
	if err != nil {
		return "", err
	}
	on, err := f.Source.StudentsOn(ctx, s.Unit)
	if err != nil || on {
		return standing, err
	}
	return domain.StudentsOff, nil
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
		ok, err := f.maySee(inUnit, l, child)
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
		return tenancy.Scope{Subject: subject, Unit: l.Unit, Foundation: l.Foundation, Child: child, ChildClass: class, Guardian: l.Guardian, Self: l.Student != (value.ID{}), Write: true}, nil
	}
	return tenancy.Scope{}, tenancy.ErrForbidden
}

// MyChildren lists every child the caller may see, unit by unit: a guardian's children, or the student themself.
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
		children, err := f.childrenOf(l.scope(ctx, subject), l)
		if err != nil {
			return nil, fmt.Errorf("list children: %w", err)
		}
		out = append(out, children...)
	}
	return out, nil
}

func (f *Families) childrenOf(ctx context.Context, l FamilyLink) ([]FamilyChild, error) {
	if l.Student == (value.ID{}) {
		return f.Source.Children(ctx, l.Guardian)
	}
	ok, err := f.maySee(ctx, l, l.Student)
	if err != nil || !ok {
		return nil, err
	}
	self, err := f.Source.Card(ctx, l.Student)
	self.Self = true
	return []FamilyChild{self}, err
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
