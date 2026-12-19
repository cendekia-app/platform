package application

import (
	"context"
	"errors"
)

// ClerkInvitation carries the provider reference and the private email link.
type ClerkInvitation struct{ ID, URL string }

// Provider errors never include request or response data.
var (
	ErrEmailExists         = errors.New("auth: identity already exists")
	ErrIdentityUnavailable = errors.New("auth: identity provider unavailable")
	ErrEmailUnverified     = errors.New("auth: no verified primary address")
)

// IdentityProvider is the external identity port from spec 0003.
type IdentityProvider interface {
	CreateInvitation(context.Context, string, string, int) (ClerkInvitation, error)
	RevokeInvitation(context.Context, string) error
	PrimaryVerifiedEmail(context.Context, string) (string, error)
	BanUser(context.Context, string) error
	UnbanUser(context.Context, string) error
	RevokeSessions(context.Context, string) error
	DisableMFA(context.Context, string) error
	HasSecondFactor(context.Context, string) (bool, error)
}
