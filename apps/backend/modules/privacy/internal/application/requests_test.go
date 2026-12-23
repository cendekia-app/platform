package application

import (
	"errors"
	"testing"
	"time"
)

func TestRequestTiming(t *testing.T) {
	now := time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)
	for _, delta := range []time.Duration{-192 * time.Hour, -168 * time.Hour, 0, time.Second} {
		r := Request{ReceivedAt: now.Add(delta)}
		err := r.Receive(now, 72)
		if delta > 0 || delta < -168*time.Hour {
			if !errors.Is(err, Invalid) {
				t.Fatal(err)
			}
			continue
		}
		if err != nil || r.Status != "received" || !r.DueAt.Equal(r.ReceivedAt.Add(72*time.Hour)) {
			t.Fatal(r, err)
		}
	}
	for _, test := range []struct {
		from, to, note string
		ok             bool
	}{
		{"received", "in_progress", "", true}, {"received", "completed", "done", false}, {"in_progress", "completed", "done", true}, {"received", "refused", "why", true}, {"in_progress", "refused", "  ", false}, {"refused", "completed", "done", false},
	} {
		if (Request{Status: test.from}).CanMove(test.to, test.note) != test.ok {
			t.Fatal(test)
		}
	}
}
