package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestDatedLines(t *testing.T) {
	t.Parallel()
	a, b, c := value.NewID(), value.NewID(), value.NewID()
	day, err := value.ParseDate("2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	link := func(from, to value.ID, start, end int) Credential {
		return Credential{ID: value.NewID(), Staff: from, SuperiorID: to, StartsOn: day.AddDays(start), EndsOn: day.AddDays(end), Kind: Superior}
	}
	rows := []Credential{link(a, b, 0, 5), link(b, c, 5, 10)}
	for _, tc := range []struct {
		line Credential
		want error
	}{
		{link(c, a, 5, 7), ErrCircle}, {link(c, a, 6, 7), nil}, {link(c, a, 0, 4), nil}, {link(c, c, 1, 2), ErrCircle}, {link(a, c, 5, 9), ErrPeriodConflict}, {link(a, c, 6, 9), nil},
	} {
		if got := tc.line.Check(rows); !errors.Is(got, tc.want) {
			t.Errorf("check returned %v, want %v", got, tc.want)
		}
	}
}
