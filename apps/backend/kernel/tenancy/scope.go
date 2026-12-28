// Package tenancy owns who a request acts for and on which unit (the tenant). The
// unit header names the unit; a Resolver, filled by the access module, turns the
// signed-in subject and that unit into a Scope or refuses; db.InTenantBatch hands
// the Scope to row-level security. Every tenant request passes through here, so
// a forged unit header is refused in one place.
package tenancy

import (
	"context"
	"errors"
	"net/netip"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Header names the unit a request acts on.
const Header = "X-Unit-ID"

// FoundationHeader selects a read-only foundation scope.
const FoundationHeader = "X-Foundation-ID"

// ChildHeader names the child a guardian's request is about.
const ChildHeader = "X-Child-ID"

// LocalSubject is the subject of every request when sign-in is turned off,
// which config allows only with APP_ENV=local.
const LocalSubject = "00000000-0000-7000-8000-000000000001"

// Scope is what one request may do: who is asking, the unit it acts on, the
// foundation that unit belongs to, and whether it may write there. A read-only
// scope (a foundation board member) leaves the database's write unit unset, so
// row-level security refuses every write whatever the code above it does; its
// foundation stays set, so it still reads what the foundation owns. A zero
// Foundation leaves tenancy.current_foundation() null, which matches no row.
type Scope struct {
	Support        string
	SupportGrantID value.ID
	Subject        string
	Unit           value.ID
	Foundation     value.ID
	Write          bool
	Units          []value.ID // Readable units for a foundation request. Unit is unset.
	// Child and Guardian are set on a family request only (ADR 0021): the caller is Guardian and sees this one child
	// of Unit. The database then runs as cendekia_family, which reads only what a migration grants it.
	Child, Guardian value.ID
	// Self is set instead of Guardian when the caller is Child: a student signed in as themself (0038).
	Self bool
	// ChildClass is the class Child is in today, zero while there is none.
	ChildClass value.ID
}

// Family reports whether the scope covers one child, for a guardian or for the child themself.
func (s Scope) Family() bool { return s.Child != (value.ID{}) }

// Pupil is the student who is signed in.
type Pupil struct {
	ID    value.ID
	Class value.ID // the class of today, zero while there is none
}

// PupilFrom returns the signed-in student of a family request. It answers false for everybody else, a guardian of that
// student included, so work handed in under it is the student's own (0038 FR-012). In a policy, use
// tenancy.family_pupil().
func PupilFrom(ctx context.Context) (Pupil, bool) {
	s, ok := From(ctx)
	if !ok || !s.Family() || !s.Self {
		return Pupil{}, false
	}
	return Pupil{ID: s.Child, Class: s.ChildClass}, true
}

// UnitOnly returns ctx with a family scope widened to a read of its unit, for facts about the school that concern no
// child: whether the unit has a module, its service hours, who leads a class. Nothing about a child or a family is read
// through it.
func UnitOnly(ctx context.Context) context.Context {
	s, ok := From(ctx)
	if !ok || !s.Family() {
		return ctx
	}
	return With(ctx, Scope{Subject: s.Subject, Unit: s.Unit, Foundation: s.Foundation})
}

// EachUnit runs fn for every unit a foundation request may read, under a read of that unit alone. A reader made for one unit then
// answers for each of them, and row-level security never sees two units at once.
func EachUnit(ctx context.Context, fn func(ctx context.Context, unit value.ID) error) error {
	s, ok := From(ctx)
	if !ok || s.Write || len(s.Units) == 0 {
		return ErrForbidden
	}
	for _, id := range s.Units {
		one := s
		one.Unit, one.Units = id, nil
		if err := fn(With(ctx, one), id); err != nil {
			return err
		}
	}
	return nil
}

// ErrForbidden is returned by a Resolver when the subject may not act on the
// unit, including when the unit does not exist, so unit IDs cannot be probed.
var ErrForbidden = errors.New("tenancy: subject may not act on this unit")

// Directory returns stored unit-to-foundation bindings visible under RLS.
type Directory interface {
	Bindings(context.Context) (map[value.ID]value.ID, error)
}

// Resolver decides both unit and read-only foundation scopes.
type Resolver interface {
	ResolveFoundation(ctx context.Context, subject string, foundation value.ID) (Scope, error)
	Resolve(ctx context.Context, subject string, unit value.ID) (Scope, error)
}

// FamilyResolver decides whether an account may see a child now. It asks its sources on every request and answers
// ErrForbidden for a child that is unknown, someone else's or no longer allowed, without saying which.
type FamilyResolver interface {
	ResolveChild(ctx context.Context, subject string, child value.ID) (Scope, error)
}

type (
	scopeKey   struct{}
	subjectKey struct{}
	consoleKey struct{}
	actorKey   struct{}
)

// ActorKind distinguishes human user sessions from system jobs.
type ActorKind string

const (
	// ActorUser is a signed-in human user.
	ActorUser ActorKind = "user"
	// ActorSystem is a trusted internal process such as the demo seeder.
	ActorSystem ActorKind = "system"
)

// Actor identifies who performs an operation for audit attribution.
type Actor struct {
	Kind      ActorKind
	Subject   string
	Role      string     // the role the permission was granted under, when known
	IP        netip.Addr // the caller's address, zero when unknown
	UserAgent string
}

// With returns a context carrying s.
func With(ctx context.Context, s Scope) context.Context {
	return context.WithValue(context.WithValue(ctx, consoleKey{}, false), scopeKey{}, s)
}

// HasTenantOrigin preserves staff attribution for audit even when console
// database work masks the original scope. It grants no access to that scope.
func HasTenantOrigin(ctx context.Context) bool {
	_, ok := ctx.Value(scopeKey{}).(Scope)
	return ok
}

// From returns the active tenant scope. Console work cannot use it.
func From(ctx context.Context) (Scope, bool) {
	if IsConsole(ctx) {
		return Scope{}, false
	}
	s, ok := ctx.Value(scopeKey{}).(Scope)
	return s, ok
}

// WithSubject returns a context carrying the signed-in subject (the Clerk user
// ID), set by authentication before the unit is resolved.
func WithSubject(ctx context.Context, subject string) context.Context {
	return context.WithValue(ctx, subjectKey{}, subject)
}

// SubjectFrom returns the subject stored by WithSubject.
func SubjectFrom(ctx context.Context) (string, bool) {
	s, ok := ctx.Value(subjectKey{}).(string)
	return s, ok && s != ""
}

// WithConsole returns a context carrying console scope for db.InConsoleBatch.
func WithConsole(ctx context.Context) context.Context {
	return context.WithValue(ctx, consoleKey{}, true)
}

// IsConsole reports whether ctx carries console scope.
func IsConsole(ctx context.Context) bool {
	v, ok := ctx.Value(consoleKey{}).(bool)
	return ok && v
}

// WithActor returns a context carrying a for audit attribution.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

// ActorFrom returns the Actor stored by WithActor.
func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(Actor)
	return a, ok && a.Kind != "" && a.Subject != ""
}

// Console identity is set by authentication for a verified console account.
// It grants no permission. Access still checks the current console membership.
type consoleIdentityKey struct{}

func WithConsoleIdentity(ctx context.Context) context.Context {
	subject, _ := SubjectFrom(ctx)
	return context.WithValue(ctx, consoleIdentityKey{}, subject)
}

func IsConsoleIdentity(ctx context.Context) bool {
	subject, ok := SubjectFrom(ctx)
	return ok && ctx.Value(consoleIdentityKey{}) == subject
}
