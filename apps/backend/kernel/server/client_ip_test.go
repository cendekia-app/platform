package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPeer(t *testing.T) {
	const peer = "127.0.0.1:90"
	for _, tc := range []struct {
		trusted     bool
		chain, want string
	}{
		{false, "203.0.113.1", peer},
		{true, "192.0.2.1, 203.0.113.2", "203.0.113.2"},
		{true, "192.0.2.1, invalid", peer},
	} {
		if got := ClientPeer(peer, tc.chain, tc.trusted, ""); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}

func TestClientPeerBalancer(t *testing.T) {
	const peer = "127.0.0.1:80"
	const balancer = "192.0.2.10"
	for _, client := range []string{"203.0.113.1", "2001:db8::1"} {
		if got := ClientPeer(peer, "192.0.2.9, "+client+", "+balancer, true, balancer); got != client {
			t.Errorf("got %s want %s", got, client)
		}
		if got := ClientPeer(peer, balancer+", "+client, true, balancer); got != client {
			t.Errorf("direct client: %s", got)
		}
	}
}

func TestClientIP(t *testing.T) {
	for _, tc := range []struct {
		service bool
		want    string
	}{{false, "192.0.2.1"}, {true, "203.0.113.2"}} {
		var got string
		h := clientIP(tc.service, "")(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = ClientIP(r.Context()).String() }))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.2")
		h.ServeHTTP(httptest.NewRecorder(), req)
		if got != tc.want {
			t.Errorf("trusted=%t: got %s want %s", tc.service, got, tc.want)
		}
	}
}
