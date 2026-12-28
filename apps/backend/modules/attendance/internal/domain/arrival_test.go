package domain

import (
	"testing"
	"time"
)

func TestGatePairingWindow(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	d, err := NewDevice("A", "kiosk", "", "0123456789abcdef", now)
	if err != nil || d.State(now) != "waiting" || d.State(now.Add(10*time.Minute)) != "expired" {
		t.Fatal("incorrect pairing window")
	}
	d.Expires = nil
	if d.State(now) != "active" {
		t.Fatal("paired kiosk unavailable")
	}
	d.Revoked = &now
	if d.State(now) != "revoked" {
		t.Fatal("revocation ignored")
	}
}
