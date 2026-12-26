// Package authz declares how the kernel asks whether the caller may perform an
// operation. The access module implements Authorizer from its role ×
// permission matrix (spec 0005); the kernel calls it after the tenancy scope is
// set, with the permission each operation declares in its registration
// metadata. Authorisation is never decided from identity-provider metadata.
package authz

import (
	"context"
	"errors"
)

// ErrForbidden means the caller's roles in the request's scope do not hold the
// permission. The kernel answers it with 403 forbidden before the handler runs.
var ErrForbidden = errors.New("authz: forbidden")

// Authorizer decides whether the caller in ctx holds a permission.
//
// On a tenant route ctx carries the caller's tenancy.Scope; on a console route
// it carries only the subject, and the implementation checks console
// membership. Authorize returns nil when allowed, ErrForbidden (possibly
// wrapped) when refused, and any other error when the decision could not be
// made, which the kernel treats as unavailable, never as allowed.
type Authorizer interface {
	Authorize(ctx context.Context, permission string) error
}

// Func adapts a function to Authorizer, for tests and fakes.
type Func func(ctx context.Context, permission string) error

// Authorize calls f.
func (f Func) Authorize(ctx context.Context, permission string) error { return f(ctx, permission) }

// Catalogue tells the kernel which permissions exist, so it can refuse to
// start when an operation declares none, declares one the catalogue does not
// know, or puts a console permission on a route outside /console (spec 0005
// FR-002). The access module implements it from its matrix.
type Catalogue interface {
	// Declared reports whether permission is in the catalogue or belongs to
	// every signed-in account.
	Declared(permission string) bool
	// ConsoleOnly reports whether only console staff hold permission.
	ConsoleOnly(permission string) bool
	// ConsoleGrant reports whether console staff hold permission, alone or
	// shared with unit roles.
	ConsoleGrant(permission string) bool
}

type freshReadKey struct{}

// FreshReads asks the authorizer and relation resolver to bypass warm answers for deferred work.
func FreshReads(ctx context.Context) context.Context {
	return context.WithValue(ctx, freshReadKey{}, true)
}

func NeedsFreshReads(ctx context.Context) bool { return ctx.Value(freshReadKey{}) == true }
