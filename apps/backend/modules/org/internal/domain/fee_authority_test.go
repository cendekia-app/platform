package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(raw string) value.Date {
	d, err := value.ParseDate(raw)
	if err != nil {
		panic(err)
	}
	return d
}

func rule(edit func(*FeeRule)) FeeRule {
	r := FeeRule{Ownership: "private", Stream: "sekolah", Kinds: []string{"spp", "activity", "spp"}, Relief: true, Custody: true,
		From: day("2026-07-01"), Through: day("2027-06-30"), Issuer: "Pengurus yayasan", DecreeNumber: "SK/1", Jurisdiction: "Kota Bandung", DecreedOn: day("2026-06-20")}
	edit(&r)
	return r
}

func TestFeeRule(t *testing.T) {
	today := day("2026-12-24")
	for name, c := range map[string]struct {
		edit  func(*FeeRule)
		field string
	}{
		"private with relief":         {func(*FeeRule) {}, ""},
		"public voluntary only":       {func(r *FeeRule) { r.Ownership, r.Kinds, r.Relief, r.Voluntary = "public", nil, false, true }, ""},
		"public compulsory":           {func(r *FeeRule) { r.Ownership = "public" }, "allowedFeeKinds"},
		"nothing allowed":             {func(r *FeeRule) { r.Kinds = nil }, "allowedFeeKinds"},
		"unknown kind":                {func(r *FeeRule) { r.Kinds = []string{"parking"} }, "allowedFeeKinds"},
		"no relief":                   {func(r *FeeRule) { r.Relief = false }, "reliefApproved"},
		"opening without custody":     {func(r *FeeRule) { r.Opening, r.Custody = true, false }, "openingApproved"},
		"unknown ownership":           {func(r *FeeRule) { r.Ownership = "unknown" }, "ownership"},
		"unknown stream":              {func(r *FeeRule) { r.Stream = "other" }, "educationStream"},
		"ends before it starts":       {func(r *FeeRule) { r.Through = r.From.AddDays(-1) }, "validThrough"},
		"already over":                {func(r *FeeRule) { r.Through = today.AddDays(-1) }, "validThrough"},
		"longer than three years":     {func(r *FeeRule) { r.Through = r.From.AddDays(1200) }, "validThrough"},
		"decree signed in the future": {func(r *FeeRule) { r.DecreedOn = today.AddDays(1) }, "decreedOn"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := rule(c.edit).Clean(today)
			var field FieldError
			errors.As(err, &field)
			if field.Field != c.field {
				t.Fatalf("field = %q, want %q (%v)", field.Field, c.field, err)
			}
			if err == nil && c.field == "" && len(got.Kinds) > 2 {
				t.Fatalf("kinds not deduplicated: %v", got.Kinds)
			}
		})
	}
}

func TestFeeAuthorityDecide(t *testing.T) {
	maker, checker := value.NewID(), value.NewID()
	now := time.Now()
	for name, c := range map[string]struct {
		status, decision string
		staff            value.ID
		want             string
		err              error
	}{
		"another approves":     {"proposed", "approve", checker, "approved", nil},
		"proposer approves":    {"proposed", "approve", maker, "", ErrAuthoritySelf},
		"proposer withdraws":   {"proposed", "reject", maker, "rejected", nil},
		"anyone stops it":      {"approved", "revoke", maker, "revoked", nil},
		"approve twice":        {"approved", "approve", checker, "", ErrAuthorityDecided},
		"bring back a stopped": {"revoked", "approve", checker, "", ErrAuthorityDecided},
		"stop a mere proposal": {"proposed", "revoke", checker, "", ErrAuthorityDecided},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := FeeAuthorityRecord{Status: c.status, ProposedBy: maker, ProposedAt: now}.Decide(c.staff, c.decision)
			if got != c.want || !errors.Is(err, c.err) {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}
