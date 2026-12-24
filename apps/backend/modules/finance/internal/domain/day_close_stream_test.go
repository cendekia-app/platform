package domain

import (
	"errors"
	"testing"
)

func TestMatchStreams(t *testing.T) {
	t.Parallel()
	held := []StreamClose{{Stream: "fees", Expected: 5000}, {Stream: "contributions"}}
	for name, tc := range map[string]struct {
		counts []StreamCount
		want   error
	}{
		"both":      {[]StreamCount{{"contributions", 0}, {"fees", 4000}}, nil},
		"left out":  {[]StreamCount{{"fees", 5000}}, ErrStreamCount},
		"none":      {nil, ErrStreamCount},
		"twice":     {[]StreamCount{{"fees", 1}, {"fees", 2}}, ErrCashInvalid},
		"repeated":  {[]StreamCount{{"fees", 1}, {"contributions", 2}, {"fees", 3}}, ErrCashInvalid},
		"negative":  {[]StreamCount{{"fees", -1}, {"contributions", 0}}, ErrCashInvalid},
		"too large": {[]StreamCount{{"fees", MaxCash + 1}, {"contributions", 0}}, ErrCashInvalid},
	} {
		out, err := MatchStreams(held, tc.counts)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
		if tc.want == nil && (out[0].Difference() != -1000 || out[1].Difference() != 0) {
			t.Errorf("%s: %+v", name, out)
		}
	}
	if out, err := MatchStreams(nil, []StreamCount{{"fees", 700}}); err != nil || len(out) != 1 || out[0].Difference() != 700 {
		t.Errorf("unexpected money: %+v %v", out, err)
	}
	if held[0].Counted != 0 {
		t.Error("the input changed")
	}
	d := DayClose{Status: "counted", Streams: []StreamClose{{Stream: "fees", Expected: 5000, Counted: 4000}}}
	if err := d.CheckLock(""); !errors.Is(err, ErrNoteRequired) {
		t.Errorf("a fee difference locks without a note: %v", err)
	}
}
