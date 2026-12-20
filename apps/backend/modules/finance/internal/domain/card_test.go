package domain

import (
	"errors"
	"regexp"
	"testing"
)

func TestCardTransitions(t *testing.T) {
	for _, tc := range []struct {
		status, reason string
		version        int32
		want           error
	}{
		{"active", "lost", 1, nil}, {"active", "damaged", 1, nil}, {"active", "misuse", 1, nil}, {"active", "replaced", 1, nil}, {"blocked", "lost", 2, ErrInvalidStatus}, {"active", "other", 1, ErrInvalidStatus}, {"active", "lost", 2, ErrStaleVersion},
	} {
		c := Card{Status: tc.status, Version: 1}
		if tc.status == "blocked" {
			c.Version = 2
		}
		if err := c.CanBlock(tc.version, tc.reason); !errors.Is(err, tc.want) {
			t.Errorf("%+v got %v", tc, err)
		}
	}
	seen := map[string]bool{}
	pattern := regexp.MustCompile("^[A-Z2-7]{26}$")
	for range 100 {
		code := NewCardCode()
		if seen[code] || !pattern.MatchString(code) {
			t.Fatal("invalid or repeated opaque code")
		}
		seen[code] = true
	}
}
