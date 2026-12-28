// Package clerk implements the auth identity port with the Clerk Backend API.
package clerk

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	sdk "github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/invitation"
	"github.com/clerk/clerk-sdk-go/v2/session"
	"github.com/clerk/clerk-sdk-go/v2/user"

	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

type provider struct {
	invites  *invitation.Client
	users    *user.Client
	sessions *session.Client
}

// New uses a dedicated client so API credentials and timeouts stay local.
func New(key string) auth.IdentityProvider {
	if key == "" {
		return auth.UnavailableIdentity{}
	}
	return newProvider(&sdk.ClientConfig{BackendConfig: sdk.BackendConfig{Key: &key, HTTPClient: &http.Client{Timeout: 5 * time.Second}}})
}

func newProvider(config *sdk.ClientConfig) *provider {
	return &provider{invitation.NewClient(config), user.NewClient(config), session.NewClient(config)}
}

func (p *provider) CreateInvitation(ctx context.Context, email, redirect string, days int) (auth.ClerkInvitation, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	notify, ttl := false, int64(days)
	result, err := p.invites.Create(ctx, &invitation.CreateParams{EmailAddress: email, RedirectURL: &redirect, Notify: &notify, ExpiresInDays: &ttl})
	if err != nil {
		var response *sdk.APIErrorResponse
		if !errors.As(err, &response) || (response.HTTPStatusCode != http.StatusConflict && response.HTTPStatusCode != http.StatusUnprocessableEntity) {
			return auth.ClerkInvitation{}, auth.ErrIdentityUnavailable
		}
		// A duplicate invitation must not be confused with an existing user.
		existing, lookupErr := p.users.List(ctx, &user.ListParams{EmailAddresses: []string{email}})
		if lookupErr == nil && len(existing.Users) > 0 {
			return auth.ClerkInvitation{}, auth.ErrEmailExists
		}
		return auth.ClerkInvitation{}, auth.ErrIdentityUnavailable
	}
	if result.ID == "" || result.URL == "" {
		return auth.ClerkInvitation{}, auth.ErrIdentityUnavailable
	}
	return auth.ClerkInvitation{ID: result.ID, URL: result.URL}, nil
}

func (p *provider) PrimaryVerifiedEmail(ctx context.Context, id string) (string, error) {
	u, err := p.users.Get(ctx, id)
	if err != nil || u.ID != id {
		return "", auth.ErrIdentityUnavailable
	}
	for _, address := range u.EmailAddresses {
		if address != nil && u.PrimaryEmailAddressID != nil && address.ID == *u.PrimaryEmailAddressID && address.Verification != nil && address.Verification.Status == "verified" && address.EmailAddress != "" {
			return strings.ToLower(address.EmailAddress), nil
		}
	}
	return "", auth.ErrEmailUnverified
}

func (p *provider) HasSecondFactor(ctx context.Context, id string) (bool, error) {
	u, err := p.users.Get(ctx, id)
	if err != nil || u.ID != id {
		return false, auth.ErrIdentityUnavailable
	}
	return u.TwoFactorEnabled, nil
}

func (p *provider) RevokeInvitation(ctx context.Context, id string) error {
	_, err := p.invites.Revoke(ctx, id)
	return sanitized(err)
}

func (p *provider) BanUser(ctx context.Context, id string) error {
	_, err := p.users.Ban(ctx, id)
	return sanitized(err)
}

func (p *provider) UnbanUser(ctx context.Context, id string) error {
	_, err := p.users.Unban(ctx, id)
	return sanitized(err)
}

func (p *provider) DisableMFA(ctx context.Context, id string) error {
	_, err := p.users.DeleteMFA(ctx, &user.DeleteMFAParams{ID: id})
	return sanitized(err)
}

func (p *provider) RevokeSessions(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	active := "active"
	for {
		page, err := p.sessions.List(ctx, &session.ListParams{UserID: &id, Status: &active})
		if err != nil {
			return auth.ErrIdentityUnavailable
		}
		if len(page.Sessions) == 0 {
			return nil
		}
		for _, s := range page.Sessions {
			if s == nil || s.ID == "" || s.UserID != id {
				return auth.ErrIdentityUnavailable
			}
			if _, err := p.sessions.Revoke(ctx, &session.RevokeParams{ID: s.ID}); err != nil {
				return auth.ErrIdentityUnavailable
			}
		}
		if int64(len(page.Sessions)) >= page.TotalCount {
			return nil
		}
	}
}

func sanitized(err error) error {
	if err != nil {
		return auth.ErrIdentityUnavailable
	}
	return nil
}
