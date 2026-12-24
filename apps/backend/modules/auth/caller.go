package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// Caller answers who signed in, also when that person has no Cendekia account yet.
type Caller interface {
	// Key is the same for one person every time and does not reveal their Clerk user ID. It is empty when nobody signed in.
	Key(ctx context.Context) string
	// VerifiedEmail answers ErrEmailUnverified or ErrIdentityUnavailable when there is no proven address.
	VerifiedEmail(ctx context.Context) (string, error)
}

type caller struct{ identity IdentityProvider }

func newCaller(in identityOnly) Caller { return caller{identity: in.Provider} }

func (caller) Key(ctx context.Context) string {
	user := http.SignedInUser(ctx)
	if user == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("cendekia.caller:" + user))
	return hex.EncodeToString(sum[:])
}

func (c caller) VerifiedEmail(ctx context.Context) (string, error) {
	user := http.SignedInUser(ctx)
	if user == "" || c.identity == nil {
		return "", application.ErrIdentityUnavailable
	}
	return c.identity.PrimaryVerifiedEmail(ctx, user) //nolint:wrapcheck // Callers compare auth's own errors.
}
