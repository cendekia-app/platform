package domain_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestValidateFormat(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, format string
		reset        domain.Reset
		ok           bool
	}{
		{"yearly with year", "KW/{YYYY}/{SEQ:6}", domain.Yearly, true},
		{"roman month", "KWT/{ROM}/{YYYY}/{SEQ:5}", domain.Monthly, true},
		{"never needs no period", "KW-{SEQ:6}", domain.Never, true},
		{"short year", "KW{YY}{MM}-{SEQ:4}", domain.Monthly, true},
		{"yearly without a year token", "KW/{SEQ:6}", domain.Yearly, false},
		{"two sequences", "KW/{YYYY}/{SEQ:6}/{SEQ:2}", domain.Yearly, false},
		{"no sequence", "KW/{YYYY}/ABC", domain.Yearly, false},
		{"lowercase", "kw/{YYYY}/{SEQ:6}", domain.Yearly, false},
		{"sequence width above 9", "{YYYY}-{SEQ:12}", domain.Yearly, false},
		{"sequence width 0", "KW{YYYY}{SEQ:0}", domain.Yearly, false},
		{"monthly without a month", "KW/{YYYY}/{SEQ:6}", domain.Monthly, false},
		{"monthly without a year", "KW/{MM}/{SEQ:6}", domain.Monthly, false},
		{"unknown token", "KW/{YYYY}/{FOO}/{SEQ:6}", domain.Yearly, false},
		{"unclosed token", "KW/{YYYY/{SEQ:6}", domain.Yearly, false},
		{"too short", "KW-1", domain.Never, false},
		{"expands past 40", "ABCDEFGHIJKLMNOPQRSTUVWXYZ/{YYYY}/{SEQ:9}", domain.Yearly, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := domain.ValidateFormat(tc.format, tc.reset)
			if tc.ok != (err == nil) {
				t.Fatalf("ValidateFormat(%q, %s) = %v, want ok=%v", tc.format, tc.reset, err, tc.ok)
			}
			if !tc.ok && !errors.Is(err, domain.ErrInvalidFormat) {
				t.Fatalf("error %v does not wrap ErrInvalidFormat", err)
			}
		})
	}
}

func TestExpand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		format string
		seq    int64
		on     string
		want   string
	}{
		{"KW/{YYYY}/{SEQ:6}", 1, "2027-01-11", "KW/2027/000001"},
		{"KW/{YYYY}/{SEQ:6}", 40, "2027-01-11", "KW/2027/000040"},
		{"KWT/{ROM}/{YYYY}/{SEQ:5}", 1, "2027-01-11", "KWT/I/2027/00001"},
		{"KWT/{ROM}/{YYYY}/{SEQ:5}", 7, "2027-12-02", "KWT/XII/2027/00007"},
		{"KW{YY}{MM}-{SEQ:4}", 12, "2027-03-31", "KW2703-0012"},
		{"KW/{YYYY}/{SEQ:3}", 1532, "2027-06-01", "KW/2027/1532"},
		{"KW/{YYYY}/{SEQ:6}", 812, "2027-12-31", "KW/2027/000812"},
	} {
		if got := domain.Expand(tc.format, tc.seq, day(t, tc.on)); got != tc.want {
			t.Errorf("Expand(%q, %d, %s) = %q, want %q", tc.format, tc.seq, tc.on, got, tc.want)
		}
	}
}

func TestPeriodKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		reset domain.Reset
		on    string
		want  string
	}{
		{domain.Yearly, "2027-12-31", "2027"},
		{domain.Yearly, "2028-01-02", "2028"},
		{domain.Monthly, "2027-01-11", "2027-01"},
		{domain.Never, "2027-01-11", "all"},
	} {
		if got := domain.PeriodKey(tc.reset, day(t, tc.on)); got != tc.want {
			t.Errorf("PeriodKey(%s, %s) = %q, want %q", tc.reset, tc.on, got, tc.want)
		}
	}
}
