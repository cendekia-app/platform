package postgres

import (
	"testing"
	"time"
)

func TestGuardianPINHash(t *testing.T) {
	var pepper [32]byte
	pepper[0] = 1
	a, b := HashPIN("319827", pepper), HashPIN("319827", pepper)
	if a == b || !CheckPIN(a, "319827", pepper) || CheckPIN(a, "319828", pepper) || CheckPIN(a, "319827", [32]byte{}) || CheckPIN("bad", "319827", pepper) {
		t.Fatal("salt, verification or pepper mismatch")
	}
}

func TestGuardianPepperRotation(t *testing.T) {
	v := &Vault{peppers: map[int16][32]byte{1: {1}, 2: {2}}, current: 2}
	store := StudentStore{Vault: v}
	p := pinRecord{hash: HashPIN("319827", v.peppers[1]), pepper: 1, failed: 2}
	for range 2 {
		result, outcome, err := store.comparePIN(&p, "319827", time.Time{}, CheckPIN)
		if err != nil || !result.Correct || outcome != "success" || p.failed != 0 || p.pepper != 2 {
			t.Fatalf("rotation %s: %v", outcome, err)
		}
	}
}
