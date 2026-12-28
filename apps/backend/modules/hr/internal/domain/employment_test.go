package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	if s == "" {
		return value.Date{}
	}
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func paper(t *testing.T, kind, from, to string) Paper {
	t.Helper()
	return Paper{ID: value.NewID(), Kind: kind, StartsOn: day(t, from), EndsOn: day(t, to), Version: 1}
}

func TestContractLength(t *testing.T) {
	for _, c := range []struct {
		kind, from, to string
		ok             bool
	}{
		{Agreement, "2026-07-01", "2027-06-30", true},
		{Agreement, "2026-07-01", "2031-06-30", true},
		{Agreement, "2026-07-01", "2031-07-01", false},
		{Agreement, "2026-07-01", "", false},
		{Agreement, "2026-07-01", "2026-06-30", false},
		{Decree, "2026-07-01", "", true},
		{Decree, "2026-07-01", "2040-06-30", true},
	} {
		if _, err := paper(t, c.kind, c.from, c.to).Clean(); (err == nil) != c.ok {
			t.Errorf("%s %s to %s: %v", c.kind, c.from, c.to, err)
		}
	}
}

func TestContractsOfOnePerson(t *testing.T) {
	first := paper(t, Agreement, "2026-07-01", "2027-06-30")
	if err := paper(t, Agreement, "2027-06-30", "2028-06-29").Fits([]Paper{first}); !errors.Is(err, ErrPaperOverlap) {
		t.Errorf("a shared day: %v", err)
	}
	if err := paper(t, Agreement, "2027-07-01", "2028-06-30").Fits([]Paper{first}); err != nil {
		t.Errorf("the day after: %v", err)
	}
	if err := paper(t, Decree, "2026-07-01", "").Fits([]Paper{first}); err != nil {
		t.Errorf("a decree beside it: %v", err)
	}
	if err := first.Fits([]Paper{first}); err != nil {
		t.Errorf("itself: %v", err)
	}
	four := paper(t, Agreement, "2021-07-01", "2025-06-30")
	one, two := paper(t, Agreement, "2025-07-01", "2026-06-30"), paper(t, Agreement, "2025-07-01", "2026-07-01")
	if OverLimit([]Paper{four, one}) || !OverLimit([]Paper{four, two}) || OverLimit(nil) {
		t.Error("five years to the day are allowed, one more is not")
	}
}

func TestStanding(t *testing.T) {
	today := day(t, "2027-02-14")
	contract := paper(t, Agreement, "2026-07-01", "2027-06-30")
	ending := paper(t, Agreement, "2026-04-15", "2027-04-15") // sixty days from today
	next := paper(t, Agreement, "2027-04-16", "2028-04-15")
	old := paper(t, Agreement, "2025-07-01", "2026-06-30")
	decree := paper(t, Decree, "2020-07-01", "")
	stopped := contract
	stopped.EndedOn = day(t, "2027-01-31")
	for _, c := range []struct {
		name   string
		papers []Paper
		now    value.ID
		alert  string
	}{
		{"nothing recorded", nil, value.ID{}, ""},
		{"time left", []Paper{old, contract}, contract.ID, ""},
		{"ends soon", []Paper{ending}, ending.ID, EndsSoon},
		{"followed", []Paper{next, ending}, ending.ID, ""},
		{"nothing followed", []Paper{old}, value.ID{}, Lapsed},
		{"ended early", []Paper{stopped}, value.ID{}, Lapsed},
		{"a decree runs on", []Paper{ending, decree}, decree.ID, ""},
	} {
		if now, alert := Standing(c.papers, today); now.ID != c.now || alert != c.alert {
			t.Errorf("%s: %v %q", c.name, now.ID, alert)
		}
	}
}
