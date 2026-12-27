package http

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// InvitationLimits shares the same rolling minute across both operations.
type InvitationLimits struct {
	clock        value.Clock
	trustIngress bool
	window       invitationWindow
}

// NewInvitationLimits trusts one forwarded hop only on hosted Cloud Run services.
func NewInvitationLimits(clock value.Clock, cfg config.Config) *InvitationLimits {
	return &InvitationLimits{clock: clock, trustIngress: !cfg.IsLocal() && cfg.CloudRunService != "", window: invitationWindow{hits: make(map[string][]time.Time)}}
}

type limitedKey struct{}

const limitTitle = "Terlalu banyak permintaan. Coba lagi sebentar."

func (l *InvitationLimits) retryAfter(peer, forwarded, user string) string {
	if l.trustIngress {
		// Earlier entries can be supplied by the caller.
		last := strings.TrimSpace(forwarded[strings.LastIndexByte(forwarded, ',')+1:])
		if ip, err := netip.ParseAddr(last); err == nil {
			peer = ip.String()
		}
	}
	wait := l.window.take(l.clock.Now(), peer, user)
	if wait == 0 {
		return ""
	}
	return strconv.FormatInt(int64((wait+time.Second-1)/time.Second), 10)
}

func (l *InvitationLimits) invitationLimit(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		switch ctx.Operation().OperationID {
		case "inspectInvitation", "acceptInvitation", "inspectGuardianInvitation", "acceptGuardianInvitation",
			"inspectStudentInvitation", "acceptStudentInvitation":
			if ctx.Context().Value(limitedKey{}) == nil {
				user, _ := ctx.Context().Value(clerkUserKey{}).(string)
				var forwarded string
				if l.trustIngress {
					ctx.EachHeader(func(k, v string) {
						if strings.EqualFold(k, "X-Forwarded-For") {
							forwarded = v
						}
					})
				}
				if retry := l.retryAfter(ctx.RemoteAddr(), forwarded, user); retry != "" {
					ctx.SetHeader("Retry-After", retry)
					_ = huma.WriteErr(api, ctx, 429, limitTitle, problem(429, "rate-limited", limitTitle))
					return
				}
			}
		}
		next(ctx)
	}
}

func peerKey(remote string) string {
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

type invitationWindow struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	sweep time.Time
}

func (l *invitationWindow) take(now time.Time, remote, user string) time.Duration {
	keys := []string{peerKey(remote)}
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
	for len(l.hits)+missing > 65536 {
		// Evict an arbitrary unrelated bucket instead of denying every new peer.
		for key := range l.hits {
			if key != keys[0] && key != keys[len(keys)-1] {
				delete(l.hits, key)
				break
			}
		}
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
