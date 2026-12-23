package setting

import (
	"strings"
	"testing"
)

// Spec 0010 AC-001: a second declaration of a key, or a default outside its constraints, stops start-up.
func TestRegistryRefusesBadDeclarations(t *testing.T) {
	closeTime := KeyDef{Key: "finance.day_close_time", Module: "finance", Type: "time_of_day", Default: TimeOfDay{Hour: 15},
		Earliest: TimeOfDay{Hour: 6}, Latest: TimeOfDay{Hour: 23}}
	if _, err := registry([]KeyDef{closeTime}); err != nil {
		t.Fatal(err)
	}
	if _, err := registry([]KeyDef{closeTime, closeTime}); err == nil || !strings.Contains(err.Error(), closeTime.Key) {
		t.Errorf("duplicate key: %v", err)
	}
	late := closeTime
	late.Default = TimeOfDay{Hour: 5}
	if _, err := registry([]KeyDef{late}); err == nil {
		t.Error("a default outside the constraints was accepted")
	}
}
