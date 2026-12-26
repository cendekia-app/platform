// Package application resolves verified provider sessions to local accounts.
package application

import (
	"context"
	"fmt"
	"hash/maphash"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Account contains only the fields needed for session checks and getMyAccount.
type Account struct {
	DeactivatedAt         *time.Time
	MFAEnrolled           *bool
	ID                    value.ID
	Kind, Status          string
	StaffID, FoundationID *value.ID
	CreatedAt             time.Time
	Version               int32
}

// Accounts looks up the account linked to a verified identity, or nil when unlinked.
type Accounts interface {
	ByClerkUser(context.Context, string) (*Account, error)
}

// MFARequirements checks the account's active roles across units.
type MFARequirements interface {
	RequiresMFA(context.Context, value.ID) (bool, error)
}

// Session never caches the token's verification state.
type Session struct {
	Account  *Account
	Required bool
}

type entry struct {
	session Session
	expires time.Time
}

type shard struct {
	sync.Mutex
	entries map[string]entry
}

// Sessions serializes refreshes for one identity, including writes. A slow
// read cannot overwrite a newer deactivation. Shards bound memory and lock contention.
type Sessions struct {
	accounts Accounts
	roles    MFARequirements
	clock    value.Clock
	seed     maphash.Seed
	shards   [256]shard
}

// NewSessions builds one cache per API instance.
func NewSessions(accounts Accounts, roles MFARequirements, clock value.Clock) *Sessions {
	return &Sessions{accounts: accounts, roles: roles, clock: clock, seed: maphash.MakeSeed()}
}

// Lookup bypasses cached data for every write. Expiry starts before the
// query so database latency cannot extend the revocation window.
func (s *Sessions) Lookup(ctx context.Context, user string, fresh bool) (Session, error) {
	b := &s.shards[maphash.String(s.seed, user)%uint64(len(s.shards))]
	b.Lock()
	defer b.Unlock()
	now := s.clock.Now()
	if e, ok := b.entries[user]; !fresh && ok && now.Before(e.expires) {
		return e.session, nil
	}
	delete(b.entries, user)
	a, err := s.accounts.ByClerkUser(ctx, user)
	if err != nil {
		return Session{}, fmt.Errorf("lookup signed-in account: %w", err)
	}
	session := Session{Account: a}
	if a != nil && a.Status == "active" {
		// Console accounts require a second factor even before console membership is provisioned.
		session.Required, err = s.roles.RequiresMFA(ctx, a.ID)
		if err != nil {
			return Session{}, fmt.Errorf("check account roles: %w", err)
		}
		session.Required = session.Required || a.Kind == "console"
	}
	if b.entries == nil || len(b.entries) >= 64 {
		b.entries = make(map[string]entry)
	}
	if a != nil { // an identity without an account asks again, so it works right after accepting an invitation
		b.entries[user] = entry{session, now.Add(time.Minute)}
	}
	return session, nil
}
