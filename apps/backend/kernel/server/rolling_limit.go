package server

import (
	"net"
	"net/netip"
	"strconv"
	"sync"
	"time"
)

// maxBuckets bounds the memory of a limit when every request comes from another address.
const maxBuckets = 65536

// RollingLimit allows each key a number of attempts in a rolling window. It lives in one process, so several instances
// together allow more.
type RollingLimit struct {
	limit  int
	window time.Duration

	mu    sync.Mutex
	hits  map[string][]time.Time
	sweep time.Time
}

// NewRollingLimit allows limit attempts per key in each window.
func NewRollingLimit(limit int, window time.Duration) *RollingLimit {
	return &RollingLimit{limit: limit, window: window, hits: make(map[string][]time.Time)}
}

// PeerKey names a caller by address. An IPv6 caller owns a whole /64.
func PeerKey(remote string) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return "host:" + host
	}
	ip = ip.Unmap()
	if ip.Is6() {
		return "ip:" + netip.PrefixFrom(ip, 64).Masked().String()
	}
	return "ip:" + ip.String()
}

// RetryAfter is the Retry-After value of a wait in whole seconds, empty when there is none.
func RetryAfter(wait time.Duration) string {
	if wait <= 0 {
		return ""
	}
	return strconv.FormatInt(int64((wait+time.Second-1)/time.Second), 10)
}

// Take counts one attempt against every key, or returns how long the caller has to wait. A refused attempt counts
// against nobody.
func (l *RollingLimit) Take(now time.Time, keys ...string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	start := now.Add(-l.window)
	l.expire(now, start)
	current := make([][]time.Time, len(keys))
	var wait time.Duration
	missing := 0
	for index, key := range keys {
		times := l.hits[key]
		if len(times) == 0 {
			missing++
		}
		for len(times) > 0 && !times[0].After(start) {
			times = times[1:]
		}
		current[index] = times
		if len(times) >= l.limit {
			wait = max(wait, times[0].Sub(start))
		}
	}
	if wait > 0 {
		return wait
	}
	for len(l.hits)+missing > maxBuckets {
		l.evict(keys)
	}
	for index, key := range keys {
		current[index] = append(current[index], now)
		l.hits[key] = current[index]
	}
	return 0
}

// evict drops an arbitrary unrelated bucket instead of denying every new caller.
func (l *RollingLimit) evict(keep []string) {
	for key := range l.hits {
		if key != keep[0] && key != keep[len(keep)-1] {
			delete(l.hits, key)
			return
		}
	}
}

func (l *RollingLimit) expire(now, start time.Time) {
	if now.Before(l.sweep) {
		return
	}
	for key, times := range l.hits {
		if !times[len(times)-1].After(start) {
			delete(l.hits, key)
		}
	}
	l.sweep = now.Add(l.window)
}
