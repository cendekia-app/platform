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

// ttlCache remembers values for ttl, bounded like accessCache.
type ttlCache[K comparable, V any] struct {
	ttl     time.Duration
	clock   value.Clock
	mu      sync.Mutex
	entries map[K]ttlEntry[V]
}

type ttlEntry[V any] struct {
	v       V
	expires time.Time
}

func newTTLCache[K comparable, V any](ttl time.Duration, clock value.Clock) *ttlCache[K, V] {
	return &ttlCache[K, V]{ttl: ttl, clock: clock, entries: map[K]ttlEntry[V]{}}
}

func (c *ttlCache[K, V]) get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[k]
	if !ok || !c.clock.Now().Before(e.expires) {
		var zero V
		return zero, false
	}
	return e.v, true
}

func (c *ttlCache[K, V]) put(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxCached {
		clear(c.entries)
	}
	c.entries[k] = ttlEntry[V]{v: v, expires: c.clock.Now().Add(c.ttl)}
}

// drop forgets every entry whose key matches.
func (c *ttlCache[K, V]) drop(match func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		if match(k) {
			delete(c.entries, k)
		}
	}
}
