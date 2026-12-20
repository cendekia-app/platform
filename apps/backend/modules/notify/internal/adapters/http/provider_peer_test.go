package http

import "testing"

func TestProviderPeer(t *testing.T) {
	const peer = "127.0.0.1:90"
	for _, tc := range []struct {
		trusted     bool
		chain, want string
	}{
		{false, "203.0.113.1", peer},
		{true, "192.0.2.1, 203.0.113.2", "203.0.113.2"},
		{true, "192.0.2.1, invalid", peer},
	} {
		if got := providerPeer(peer, tc.chain, tc.trusted); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}
