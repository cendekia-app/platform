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

// ttlCache remembers values for ttl, bounded like accessCache. gen counts
// drops, so that a value read before a drop is not stored after it.
type ttlCache[K comparable, V any] struct {
	ttl     time.Duration
	clock   value.Clock
	mu      sync.Mutex
	gen     uint64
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

// load returns the remembered value of k, or reads it and remembers it. A
// drop while read runs may be the change that makes its answer stale, so the
// answer is then read again rather than stored; after three such races the
// last answer is returned without being remembered.
func (c *ttlCache[K, V]) load(k K, fresh bool, read func() (V, error)) (V, error) {
	// API reads rely on TTL alone. Relay notifications are local to workers.
	// Writes must neither read from nor populate the relation caches.
	if fresh {
		return read()
	}
	if v, ok := c.get(k); ok {
		return v, nil
	}
	var v V
	for range loadAttempts {
		gen := c.generation()
		var err error
		if v, err = read(); err != nil {
			return v, err
		}
		if c.putUnlessDropped(k, v, gen) {
			return v, nil
		}
	}
	return v, nil
}

// loadAttempts bounds how often load reads again after a drop.
const loadAttempts = 3

func (c *ttlCache[K, V]) generation() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen
}

// putUnlessDropped stores v unless a drop happened since generation gen.
func (c *ttlCache[K, V]) putUnlessDropped(k K, v V, gen uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gen != gen {
		return false
	}
	if len(c.entries) >= maxCached {
		clear(c.entries)
	}
	c.entries[k] = ttlEntry[V]{v: v, expires: c.clock.Now().Add(c.ttl)}
	return true
}

// drop forgets every entry whose key matches.
func (c *ttlCache[K, V]) drop(match func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen++
	for k := range c.entries {
		if match(k) {
			delete(c.entries, k)
		}
	}
}
