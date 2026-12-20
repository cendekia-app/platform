package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestIdentifierProvenance(t *testing.T) {
	today := wire("2027-01-04")
	for _, tc := range []struct{ entity, kind, source string }{
		{"student", "nisn", "nisn_reference"}, {"student", "nisn", "verval_pd"}, {"student", "origin_npsn", "education_registry"},
		{"student", "nik", "dukcapil_civil_record"}, {"staff", "nik", "dukcapil_civil_record"}, {"guardian", "nik", "dukcapil_civil_record"},
		{"staff", "nip", "bkn"}, {"staff", "nuptk", "education_authority"},
	} {
		t.Run(tc.entity+"_"+tc.kind+"_"+tc.source, func(t *testing.T) {
			c := Candidate{ID: value.NewID(), EntityID: value.NewID(), EntityKind: tc.entity, Namespace: tc.kind, Version: 2, HasValue: true}
			check := IssuerCheck{CandidateID: c.ID, VerifiedBy: value.NewID(), Source: tc.source, Outcome: "conflict", CheckedOn: today}
			result, err := c.Review(check, today)
			if err != nil || result.Promote || result.Check != check {
				t.Fatal("conflict must preserve provenance without promotion")
			}
			check.Outcome = "confirmed"
			result, err = c.Review(check, today)
			if err != nil || !result.Promote || result.Check != check {
				t.Fatal("confirmation lost provenance")
			}
			check.Source = "other"
			if _, err := c.Review(check, today); err == nil {
				t.Error("unrelated source accepted")
			}
		})
	}
}

func TestRejectUnavailableCandidate(t *testing.T) {
	today := wire("2027-01-04")
	c := Candidate{ID: value.NewID(), EntityID: value.NewID(), EntityKind: "student", Namespace: "nik", Version: 1, HasValue: true}
	check := IssuerCheck{CandidateID: c.ID, VerifiedBy: value.NewID(), Source: "dukcapil_civil_record", Outcome: "confirmed", CheckedOn: today}
	for _, mutate := range []func(*Candidate, *IssuerCheck){
		func(c *Candidate, _ *IssuerCheck) { c.Purged = true },
		func(c *Candidate, _ *IssuerCheck) { c.HasValue = false },
		func(_ *Candidate, v *IssuerCheck) { v.CandidateID = value.NewID() },
		func(_ *Candidate, v *IssuerCheck) { v.VerifiedBy = value.ID{} },
	} {
		current, input := c, check
		mutate(&current, &input)
		if _, err := current.Review(input, today); !errors.Is(err, ErrCandidateUnavailable) {
			t.Error("accepted missing candidate or verifier")
		}
	}
	check.CheckedOn = today.AddDays(1)
	if _, err := c.Review(check, today); err == nil {
		t.Error("accepted future check")
	}
	check.CheckedOn = today
	check.Source = "nisn_reference"
	if _, err := c.Review(check, today); err == nil {
		t.Error("wrong issuer accepted")
	}
}
