package application

import (
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// maxCached bounds the cache; past it the cache starts again empty.
const maxCached = 10_000

// accessCache remembers each subject's access per unit for ttl. The zero unit
// holds the roles the subject has in any unit, for operations that name none.
type accessCache struct {
	ttl     time.Duration
	clock   value.Clock
	mu      sync.Mutex
	entries map[accessKey]accessEntry
}

type accessKey struct {
	subject string
	unit    value.ID
}

type accessEntry struct {
	access  Access
	expires time.Time
}

func newAccessCache(ttl time.Duration, clock value.Clock) *accessCache {
	return &accessCache{ttl: ttl, clock: clock, entries: map[accessKey]accessEntry{}}
}

func (c *accessCache) get(subject string, unit value.ID) (Access, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[accessKey{subject, unit}]
	if !ok || !c.clock.Now().Before(e.expires) {
		return Access{}, false
	}
	return e.access, true
}

func (c *accessCache) put(subject string, unit value.ID, a Access) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxCached {
		clear(c.entries) // shortcut, as in tenancy.Cached: drops warm entries too.
	}
	c.entries[accessKey{subject, unit}] = accessEntry{access: a, expires: c.clock.Now().Add(c.ttl)}
}
