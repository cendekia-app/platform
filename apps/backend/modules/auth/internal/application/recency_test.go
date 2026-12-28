package application

import (
	"context"
	"testing"
)

func TestJustVerified(t *testing.T) {
	for name, tc := range map[string]struct {
		first, second int64
		want          bool
	}{
		"both just now":                     {0, 0, true},
		"password only, within ten minutes": {10, -1, true},
		"password only, too long ago":       {11, -1, false},
		"second factor too long ago":        {0, 11, false},
		"second factor just now":            {300, 2, true},
		"never":                             {-1, -1, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := JustVerified(WithProofAge(t.Context(), tc.first, tc.second)); got != tc.want {
				t.Fatalf("got %v", got)
			}
		})
	}
	if JustVerified(context.Background()) {
		t.Fatal("a request without a session counts as verified")
	}
}
