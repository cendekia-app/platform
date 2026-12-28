package server

import (
	"strconv"
	"testing"
	"time"
)

func TestRollingLimitPeers(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	for _, tc := range []struct {
		a, b    string
		limited bool
	}{
		{"[2001:db8::1]:1", "[2001:db8::2]:2", true},
		{"[2001:db8::1]:1", "[2001:db8:0:1::1]:2", false},
		{"peer-a:1", "peer-b:2", false},
	} {
		l := NewRollingLimit(10, time.Minute)
		for range 10 {
			l.Take(now, PeerKey(tc.a))
		}
		got := l.Take(now.Add(5*time.Second), PeerKey(tc.b))
		if (got > 0) != tc.limited || (tc.limited && got != 55*time.Second) {
			t.Errorf("unexpected peer bucket wait %v", got)
		}
	}
}

func TestRollingLimitCapacity(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	l := NewRollingLimit(10, time.Minute)
	for i := range 65536 {
		l.hits[strconv.Itoa(i)] = []time.Time{now}
	}
	if l.Take(now, PeerKey("192.0.2.1:1")) > 0 || len(l.hits) > 65536 {
		t.Error("full limiter denied a new peer or grew past cap")
	}
	l.Take(now.Add(time.Minute), PeerKey("192.0.2.2:1"))
	if len(l.hits) != 1 {
		t.Error("sweep retained expired peers")
	}
}

func TestRollingLimitConcurrency(t *testing.T) {
	t.Parallel()
	now := time.Unix(100, 0)
	l := NewRollingLimit(10, time.Minute)
	results := make(chan time.Duration, 100)
	for range 100 {
		go func() { results <- l.Take(now, PeerKey("192.0.2.1:1"), "user:user") }()
	}
	allowed := 0
	for range 100 {
		if <-results == 0 {
			allowed++
		}
	}
	if allowed != 10 {
		t.Fatalf("allowed %d concurrent requests", allowed)
	}
}
