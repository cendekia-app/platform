package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// 0037 BR-005 and BR-007.
func TestLeaveCheck(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	for _, c := range []struct {
		name, kind, first, last, reason string
		want                            error
	}{
		{"today", "sakit", "2027-02-12", "2027-02-12", " Demam\u202e ", nil},
		{"fourteen days ago", "izin", "2027-01-29", "2027-01-29", "Acara keluarga", nil},
		{"fifteen days ago", "izin", "2027-01-28", "2027-01-29", "Acara keluarga", ErrLeaveDays},
		{"ninety days ahead for 31 days", "izin", "2027-05-13", "2027-06-12", "Umrah", nil},
		{"ninety-one days ahead", "izin", "2027-05-14", "2027-05-14", "Umrah", ErrLeaveDays},
		{"32 days", "izin", "2027-02-12", "2027-03-15", "Umrah", ErrLeaveDays},
		{"backwards", "sakit", "2027-02-12", "2027-02-11", "Demam", ErrLeaveDays},
		{"another mark", "alpa", "2027-02-12", "2027-02-12", "Demam", ErrLeaveKind},
		{"only invisible text", "sakit", "2027-02-12", "2027-02-12", " \u202e\n", ErrLeaveReason},
		{"too long", "sakit", "2027-02-12", "2027-02-12", strings.Repeat("é", 501), ErrLeaveReason},
	} {
		got, err := Leave{Kind: c.kind, First: day(t, c.first), Last: day(t, c.last), Reason: c.reason}.Check(today)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
		if c.name == "today" && got.Reason != "Demam" {
			t.Errorf("reason %q", got.Reason)
		}
	}
}

// 0037 BR-006, FR-015 and FR-016.
func TestLeaveMeetsTheRegister(t *testing.T) {
	t.Parallel()
	pupil, today := value.NewID(), day(t, "2027-02-12")
	notice := func(kind, first, last string, cancelled bool) Leave {
		return Leave{Student: pupil, Kind: kind, First: day(t, first), Last: day(t, last), Cancelled: cancelled}
	}
	newestFirst := []Leave{notice("izin", "2027-02-10", "2027-02-12", true), notice("sakit", "2027-02-11", "2027-02-12", false), notice("izin", "2027-02-10", "2027-02-11", false)}
	for on, want := range map[string]string{"2027-02-10": "izin", "2027-02-11": "sakit", "2027-02-12": "sakit", "2027-02-13": ""} {
		if got := LeavesOn(day(t, on), newestFirst)[pupil].Kind; got != want {
			t.Errorf("%s: %q counts, want %q", on, got, want)
		}
	}

	absent := func(on, status string) ChildDay { return ChildDay{On: day(t, on), Status: status} }
	days := []ChildDay{absent("2027-02-11", "alpa"), absent("2027-02-09", "alpa"), absent("2027-02-08", "sakit"), absent("2027-01-28", "alpa")}
	if got := Unexplained(days, newestFirst, today); !slices.Equal(got, []value.Date{day(t, "2027-02-09")}) {
		t.Errorf("unexplained %v, want only 9 February", got)
	}

	register := func(status, deadline string) *Revision {
		return &Revision{Marks: []Mark{{Student: value.NewID(), Status: "alpa"}, {Student: pupil, Status: status}}, Deadline: day(t, deadline)}
	}
	registers := map[value.Date]*Revision{
		day(t, "2027-02-09"): register("alpa", "2027-02-11"), day(t, "2027-02-10"): register("alpa", "2027-02-12"), day(t, "2027-02-11"): register("izin", "2027-02-13"),
	}
	if got := notice("izin", "2027-02-09", "2027-02-12", false).ToCheck(registers, today); !slices.Equal(got, []value.Date{day(t, "2027-02-10")}) {
		t.Errorf("to check %v, want only 10 February", got)
	}
}
