package domain

import "testing"

func TestGuardianPIN(t *testing.T) {
	for _, p := range []string{"123456", "654321", "111111", "1234", "12a456"} {
		if ValidPIN(p) {
			t.Errorf("accepted weak or malformed PIN %q", p)
		}
	}
	if !ValidPIN("319827") {
		t.Fatal("rejected valid PIN")
	}
}
