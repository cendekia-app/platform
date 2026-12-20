package http

import (
	"net"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

// Bound the peer map as well as request volume. Never trust client-supplied forwarding headers.
type providerLimit struct {
	mu     sync.Mutex
	minute time.Time
	peers  map[string]int
}

func (l *providerLimit) allow(remote string, now time.Time) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	minute := now.Truncate(time.Minute)
	if l.peers == nil || !l.minute.Equal(minute) {
		l.minute = minute
		l.peers = make(map[string]int)
	}
	if l.peers[host] >= 600 || (l.peers[host] == 0 && len(l.peers) >= 4096) {
		return false
	}
	l.peers[host]++
	return true
}

func limitProvider(api huma.API, clock value.Clock, trusted bool, balancer string) huma.Middlewares {
	l := new(providerLimit)
	return huma.Middlewares{func(ctx huma.Context, next func(huma.Context)) {
		var chain string
		if trusted {
			ctx.EachHeader(func(k, v string) {
				if strings.EqualFold(k, "X-Forwarded-For") {
					chain = v
				}
			})
		}
		if clock != nil && !l.allow(providerPeer(ctx.RemoteAddr(), chain, trusted, balancer), clock.Now()) {
			_ = huma.WriteErr(api, ctx, 429, "Coba lagi nanti", problem(a.ErrLimit))
			return
		}
		next(ctx)
	}}
}

// Direct Cloud Run appends the client. An external Application Load Balancer
// appends client, forwarding-rule IP. Never count hops from the left.
func providerPeer(peer, chain string, trusted bool, balancer string) string {
	if !trusted {
		return peer
	}
	end := strings.LastIndexByte(chain, ',')
	ip := net.ParseIP(strings.TrimSpace(chain[end+1:]))
	if ip == nil {
		return peer
	}
	if end >= 0 && ip.Equal(net.ParseIP(balancer)) {
		prefix := chain[:end]
		if client := net.ParseIP(strings.TrimSpace(prefix[strings.LastIndexByte(prefix, ',')+1:])); client != nil {
			return client.String()
		}
	}
	return ip.String()
}
