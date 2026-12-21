package server

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type clientIPKey struct{}

// ClientIP returns the caller's address as the router resolved it. It is
// invalid when the request did not pass through NewRouter.
func ClientIP(ctx context.Context) netip.Addr {
	ip, _ := ctx.Value(clientIPKey{}).(netip.Addr)
	return ip
}

// clientIP resolves the caller's address once, so audit entries and limits
// never read forwarding headers themselves.
func clientIP(trusted bool, balancer string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var chain string
			if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
				chain = values[len(values)-1]
			}
			if ip, ok := parsePeer(ClientPeer(r.RemoteAddr, chain, trusted, balancer)); ok {
				r = r.WithContext(context.WithValue(r.Context(), clientIPKey{}, ip))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func parsePeer(peer string) (netip.Addr, bool) {
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	ip, err := netip.ParseAddr(peer)
	return ip.Unmap(), err == nil
}

// ClientPeer returns the caller behind the trusted proxies, or peer itself.
// Direct Cloud Run appends the client. An external Application Load Balancer
// appends client, forwarding-rule IP. Never count hops from the left.
func ClientPeer(peer, chain string, trusted bool, balancer string) string {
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
