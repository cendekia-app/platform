package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func leave(t *testing.T, kind, from, to string, days int32) Leave {
	t.Helper()
	return Leave{ID: value.NewID(), Kind: kind, StartsOn: day(t, from), EndsOn: day(t, to), Days: days, Reason: "Perlu", State: Requested, Version: 1}
}

func TestLeaveDays(t *testing.T) {
	today := day(t, "2027-02-12")
	for _, c := range []struct {
		from, to, field string
	}{
		{"2027-02-12", "2027-02-12", ""}, {"2026-11-14", "2026-11-15", ""}, {"2027-03-01", "2027-08-31", ""},
		{"2027-02-12", "2027-02-11", "body.endsOn"}, {"2026-11-13", "2026-11-15", "body.startsOn"},
		{"2028-02-14", "2028-02-15", "body.startsOn"}, {"2027-03-01", "2027-10-01", "body.endsOn"},
	} {
		_, err := leave(t, "maternity", c.from, c.to, 1).Clean(today)
		var field *FieldError
		if errors.As(err, &field); (field == nil) != (c.field == "") || (field != nil && field.Field != c.field) {
			t.Errorf("%s to %s: %v", c.from, c.to, err)
		}
	}
}

func TestAnnualLeave(t *testing.T) {
	rules := StartingRules()
	joined := Employment{JoinedOn: day(t, "2026-03-01")}
	first := leave(t, Annual, "2027-03-01", "2027-03-05", 5)
	taken := []Leave{first, leave(t, "sick", "2027-04-01", "2027-04-02", 2), leave(t, Annual, "2026-12-28", "2027-01-02", 5)}
	a := rules.Allowance(joined, taken, day(t, "2027-05-01"))
	if a.Used != 5 || a.Left() != 7 || a.From != day(t, "2027-03-01") {
		t.Fatalf("allowance = %+v", a)
	}
	for _, c := range []struct {
		name  string
		asked Leave
		want  error
	}{
		{"what is left", leave(t, Annual, "2027-05-03", "2027-05-11", 7), nil},
		{"one more", leave(t, Annual, "2027-05-03", "2027-05-12", 8), ErrAllowance},
		{"another kind", leave(t, "unpaid", "2027-05-03", "2027-05-12", 8), nil},
		{"a shared day", leave(t, "sick", "2027-03-05", "2027-03-08", 3), ErrLeaveOverlap},
		{"a holiday", leave(t, "sick", "2027-05-01", "2027-05-01", 0), ErrNoOpenDay},
	} {
		if err := c.asked.Fits(taken, a); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	var field *FieldError
	if err := leave(t, Annual, "2027-02-26", "2027-02-26", 1).Fits(nil, a); !errors.As(err, &field) {
		t.Errorf("before a year of work: %v", err)
	}
	if a := rules.Allowance(Employment{}, nil, day(t, "2027-05-01")); !a.From.IsZero() {
		t.Errorf("unknown first day holds leave back until %v", a.From)
	}
}

func TestDecisions(t *testing.T) {
	asked, by := leave(t, Annual, "2027-03-01", "2027-03-05", 5), value.NewID()
	approved, err := asked.Decide(Approved, "", by)
	if err != nil || !approved.Stands() || approved.DecidedBy != by {
		t.Fatalf("approved = %+v, %v", approved, err)
	}
	if _, err := approved.Decide(Declined, "Terlambat", by); !errors.Is(err, ErrDecided) {
		t.Errorf("a second decision: %v", err)
	}
	if _, err := asked.Decide(Revoked, "Batal", by); !errors.Is(err, ErrDecided) {
		t.Errorf("nothing to take back: %v", err)
	}
	if _, err := asked.Decide(Declined, " ", by); err == nil {
		t.Error("a refusal without a reason")
	}
	revoked, err := approved.Decide(Revoked, "Sekolah membutuhkan", by)
	if err != nil || revoked.Stands() {
		t.Errorf("revoked = %+v, %v", revoked, err)
	}
}
