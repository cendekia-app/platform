package http

import (
	"net"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Both invitation operations share a rolling minute on each API instance.
// Only the transport peer and the verified Clerk subject are trusted.
func invitationLimit(api huma.API, clock value.Clock) func(huma.Context, func(huma.Context)) {
	limiter := invitationWindow{hits: make(map[string][]time.Time)}
	return func(ctx huma.Context, next func(huma.Context)) {
		switch ctx.Operation().OperationID {
		case "inspectInvitation", "acceptInvitation":
			user, _ := ctx.Context().Value(clerkUserKey{}).(string)
			if wait := limiter.take(clock.Now(), ctx.RemoteAddr(), user); wait > 0 {
				seconds := (wait + time.Second - 1) / time.Second
				ctx.SetHeader("Retry-After", strconv.FormatInt(int64(seconds), 10))
				const title = "Terlalu banyak permintaan. Coba lagi sebentar."
				_ = huma.WriteErr(api, ctx, 429, title, problem(429, "rate-limited", title))
				return
			}
		}
		next(ctx)
	}
}

type invitationWindow struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	sweep time.Time
}

func (l *invitationWindow) take(now time.Time, remote, user string) time.Duration {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip, _ := netip.ParseAddr(host)
	keys := []string{"ip:" + ip.Unmap().String()}
	if user != "" {
		keys = append(keys, "user:"+user)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	start := now.Add(-time.Minute)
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
		if len(times) >= 10 {
			wait = max(wait, times[0].Sub(start))
		}
	}
	if wait > 0 {
		return wait
	}
	// Bound memory even when a stream of distinct peers sends invalid input.
	if len(l.hits)+missing > 65536 {
		return l.sweep.Sub(now)
	}
	for index, key := range keys {
		current[index] = append(current[index], now)
		l.hits[key] = current[index]
	}
	return 0
}

func (l *invitationWindow) expire(now, start time.Time) {
	if !now.Before(l.sweep) {
		for key, times := range l.hits {
			if !times[len(times)-1].After(start) {
				delete(l.hits, key)
			}
		}
		l.sweep = now.Add(time.Minute)
	}
}
