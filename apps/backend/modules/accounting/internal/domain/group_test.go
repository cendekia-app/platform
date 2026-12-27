package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// 0054 BR-004: a month in which both units only took a transfer back leaves nothing between them.
func TestTogetherLeavesOutWhatWasTakenBack(t *testing.T) {
	back := func(line Line, c Columns) Statement { return Statement{Activities: map[Line]Columns{line: c}} }
	for _, c := range []struct {
		in, wantIn, wantOut Columns
		out, unmatched      int64
	}{
		{in: Columns{Free: -250}, out: -250},
		{in: Columns{Restricted: -250}, out: -250},
		{in: Columns{Free: -100}, out: -250, wantOut: Columns{Free: -150}, unmatched: -150},
		{in: Columns{Free: 100}, out: -250, wantIn: Columns{Free: 100}, wantOut: Columns{Free: -250}, unmatched: -350},
	} {
		total, unmatched := Together([]Statement{back(FromUnits, c.in), back(ToUnits, Columns{Free: value.Rupiah(c.out)})})
		if total.Activities[FromUnits] != c.wantIn || total.Activities[ToUnits] != c.wantOut || int64(unmatched) != c.unmatched {
			t.Errorf("%+v and %d leave %+v, %+v and %d", c.in, c.out, total.Activities[FromUnits], total.Activities[ToUnits], unmatched)
		}
	}
}
