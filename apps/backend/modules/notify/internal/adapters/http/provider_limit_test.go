package http

import (
	"testing"
	"time"
)

func TestProviderLimit(t *testing.T) {
	var l providerLimit
	now := time.Unix(0, 0)
	for range 600 {
		if !l.allow("192.0.2.1:1234", now) {
			t.Fatal("early limit")
		}
	}
	if l.allow("192.0.2.1:4321", now) || !l.allow("192.0.2.2:1234", now) || !l.allow("192.0.2.1:4321", now.Add(time.Minute)) {
		t.Fatal("wrong provider limit window or peer")
	}
}
