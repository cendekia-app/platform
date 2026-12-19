package tenancy

import (
	"context"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// maxCached bounds the cache; past it the cache starts again empty.
const maxCached = 10_000

// Cached remembers r's answers, refusals included, for ttl per subject and
// unit, so the membership check costs one query per person per unit per ttl.
// A removed member can still read for up to ttl, but never write: a context
// marked WithFresh (every write) asks r again and refreshes the entry. Errors
// other than ErrForbidden are not remembered.
func Cached(r Resolver, ttl time.Duration, clock value.Clock) Resolver {
	return &cache{next: r, ttl: ttl, clock: clock, entries: map[cacheKey]cacheEntry{}}
}

type cacheKey struct {
	subject string
	unit    value.ID
}

type cacheEntry struct {
	scope   Scope
	err     error
	expires time.Time
}

type cache struct {
	next    Resolver
	ttl     time.Duration
	clock   value.Clock
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
}

func (c *cache) Resolve(ctx context.Context, subject string, unit value.ID) (Scope, error) {
	k := cacheKey{subject, unit}
	now := c.clock.Now()
	c.mu.Lock()
	e, ok := c.entries[k]
	c.mu.Unlock()
	if ok && now.Before(e.expires) && !isFresh(ctx) {
		return e.scope, e.err
	}
	s, err := c.next.Resolve(ctx, subject, unit)
	if err != nil && err != ErrForbidden { //nolint:errorlint // only the exact sentinel is cached
		return s, err
	}
	c.mu.Lock()
	if len(c.entries) >= maxCached {
		clear(c.entries) // shortcut: drops warm entries too; use an LRU if one instance serves >10k people per minute.
	}
	c.entries[k] = cacheEntry{scope: s, err: err, expires: now.Add(c.ttl)}
	c.mu.Unlock()
	return s, err
}

type freshKey struct{}

// WithFresh marks ctx so a cached Resolver asks its source again. The tenant
// middleware sets it on every write, so money never moves on a stale
// membership.
func WithFresh(ctx context.Context) context.Context { return context.WithValue(ctx, freshKey{}, true) }

func isFresh(ctx context.Context) bool { v, _ := ctx.Value(freshKey{}).(bool); return v }

// ResolveFoundation always rechecks the membership set.
func (c *cache) ResolveFoundation(ctx context.Context, subject string, f value.ID) (Scope, error) {
	return c.next.ResolveFoundation(ctx, subject, f)
}
