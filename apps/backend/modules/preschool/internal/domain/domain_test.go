package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t interface{ Fatal(...any) }, s string) value.Date {
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func fieldOf(err error) string {
	var f *FieldError
	if errors.As(err, &f) {
		return f.Field
	}
	return ""
}

// BR-001: whoever is allowed is a verified guardian, or holds a permit that covers the day from a verified guardian.
func TestNobodyElseMayCollect(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	rapid.Check(t, func(r *rapid.T) {
		guardians := make([]Guardian, rapid.IntRange(0, 4).Draw(r, "guardians"))
		for i := range guardians {
			guardians[i] = Guardian{ID: value.NewID(), Verified: rapid.Bool().Draw(r, "verified")}
		}
		permits := make([]Permit, rapid.IntRange(0, 6).Draw(r, "permits"))
		for i := range permits {
			first := today.AddDays(rapid.IntRange(-3, 3).Draw(r, "first"))
			permits[i] = Permit{ID: value.NewID(), Guardian: value.NewID(), First: first, Last: first.AddDays(rapid.IntRange(0, 3).Draw(r, "days")), Withdrawn: rapid.Bool().Draw(r, "withdrawn")}
			if len(guardians) > 0 && rapid.Bool().Draw(r, "linked") {
				permits[i].Guardian = guardians[rapid.IntRange(0, len(guardians)-1).Draw(r, "giver")].ID
			}
		}
		allowed := MayCollect(guardians, permits, today)
		verified := func(id value.ID) bool {
			return slices.ContainsFunc(guardians, func(g Guardian) bool { return g.ID == id && g.Verified })
		}
		for _, g := range guardians {
			_, err := Choose(allowed, &g.ID, nil, false)
			if (err == nil) != g.Verified {
				r.Fatalf("guardian verified=%v: %v", g.Verified, err)
			}
		}
		for _, p := range permits {
			want := verified(p.Guardian) && !p.Withdrawn && !today.Before(p.First) && !p.Last.Before(today)
			if _, err := Choose(allowed, nil, &p.ID, true); (err == nil) != want {
				r.Fatalf("permit %+v: %v, want allowed %v", p, err, want)
			}
			if _, err := Choose(allowed, nil, &p.ID, false); want && !errors.Is(err, ErrUnchecked) {
				r.Fatalf("without the identity check: %v", err)
			}
		}
	})
}

func TestChooseRefusesAnUnclearRequest(t *testing.T) {
	t.Parallel()
	g, p := value.NewID(), value.NewID()
	allowed := []Collector{{Guardian: &g}, {Permit: &p}}
	for name, ids := range map[string][2]*value.ID{"nobody": {}, "both": {&g, &p}, "a guardian as a permit": {nil, &g}} {
		if _, err := Choose(allowed, ids[0], ids[1], true); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPermitDays(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	for name, c := range map[string]struct {
		name        string
		first, last value.Date
		field       string
	}{
		"today":            {"Bibi  Sari ", today, today, ""},
		"the longest":      {"Bibi Sari", today.AddDays(90), today.AddDays(90 + 365), ""},
		"no name":          {"  ", today, today, "body.name"},
		"yesterday":        {"Bibi Sari", today.AddDays(-1), today, "body.firstDay"},
		"too far ahead":    {"Bibi Sari", today.AddDays(91), today.AddDays(91), "body.firstDay"},
		"ends before":      {"Bibi Sari", today.AddDays(1), today, "body.lastDay"},
		"longer than that": {"Bibi Sari", today, today.AddDays(366), "body.lastDay"},
	} {
		p, err := Permit{Name: c.name, First: c.first, Last: c.last}.Clean(today)
		if fieldOf(err) != c.field || (err != nil) != (c.field != "") {
			t.Errorf("%s: %v, want field %q", name, err, c.field)
		}
		if err == nil && p.Name != "Bibi Sari" {
			t.Errorf("%s: name %q", name, p.Name)
		}
	}
}

func TestVoidOnlyToday(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	r := GateRecord{Day: today}
	voided, err := r.Void(today, " Salah anak ")
	if err != nil || !voided.Voided || voided.VoidReason != "Salah anak" {
		t.Errorf("%+v %v", voided, err)
	}
	if _, err := voided.Void(today, "lagi"); !errors.Is(err, ErrRecordDone) {
		t.Errorf("twice: %v", err)
	}
	if _, err := r.Void(today.AddDays(1), "lupa"); !errors.Is(err, ErrRecordDone) {
		t.Errorf("a day later: %v", err)
	}
	if _, err := r.Void(today, " "); fieldOf(err) != "body.reason" {
		t.Errorf("without a reason: %v", err)
	}
}

func TestWriteClassDay(t *testing.T) {
	t.Parallel()
	a, b, now := value.NewID(), value.NewID(), time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)
	pupils := []value.ID{a, b}
	draft, err := ClassDay{}.Write("", []ChildNote{{Student: b, Note: " Ceria "}}, pupils, false, now)
	if err != nil || draft.Sent != nil || len(draft.Notes) != 2 || draft.Notes[1].Note != "Ceria" || draft.Version != 1 {
		t.Fatalf("%+v %v", draft, err)
	}
	if _, err := draft.Write("", nil, pupils, true, now); fieldOf(err) != "body.activity" {
		t.Errorf("sent without a text: %v", err)
	}
	if _, err := draft.Write("Melukis", []ChildNote{{Student: value.NewID()}}, pupils, false, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("a child of another class: %v", err)
	}
	sent, err := draft.Write("Melukis", nil, pupils, true, now)
	if err != nil || sent.Sent == nil {
		t.Fatalf("%+v %v", sent, err)
	}
	later, err := sent.Write("Melukis dan bernyanyi", nil, pupils, false, now.Add(time.Hour))
	if err != nil || later.Sent == nil || !later.Sent.Equal(now) {
		t.Errorf("a change after sending: %+v %v", later, err)
	}
	today := day(t, "2027-02-12")
	for back, want := range map[int]bool{-1: false, 0: true, 7: true, 8: false} {
		if CanWrite(today.AddDays(-back), today) != want {
			t.Errorf("%d days back: want %v", back, want)
		}
	}
}

func TestCleanObservation(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	o, err := Observation{On: today, Aspects: []string{"social", "motor", "social"}, Text: " Melompat "}.Clean(today)
	if err != nil || strings.Join(o.Aspects, ",") != "motor,social" || o.Text != "Melompat" {
		t.Errorf("%+v %v", o, err)
	}
	for field, bad := range map[string]Observation{
		"body.aspects":    {On: today, Aspects: []string{"score"}, Text: "x"},
		"body.text":       {On: today, Aspects: []string{"motor"}, Text: " "},
		"body.observedOn": {On: today.AddDays(1), Aspects: []string{"motor"}, Text: "x"},
	} {
		if _, err := bad.Clean(today); fieldOf(err) != field {
			t.Errorf("%s: %v", field, err)
		}
	}
}
