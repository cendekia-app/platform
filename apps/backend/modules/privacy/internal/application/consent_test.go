package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type consentFixture struct {
	people.Service
	authority, controller, processor value.ID
	saved                            Decision
}

func (f *consentFixture) ConsentRoles(context.Context, value.ID, value.Date) (value.ID, value.ID, error) {
	return f.controller, f.processor, nil
}
func (f *consentFixture) Guardian(context.Context, value.ID) (people.GuardianInfo, error) {
	return people.GuardianInfo{}, nil
}
func (f *consentFixture) GuardianAuthority(context.Context, value.ID, value.ID, value.Date) (value.ID, value.Date, *value.Date, error) {
	return f.authority, value.Date{}, nil, nil
}
func (f *consentFixture) Append(_ context.Context, d Decision, _ string, controller, processor value.ID) (Decision, error) {
	if controller != f.controller || processor != f.processor {
		return Decision{}, MissingRoles
	}
	f.saved = d
	return d, nil
}
func (f *consentFixture) Latest(_ context.Context, student, guardian value.ID, _ string) (value.ID, error) {
	if f.saved.StudentID == student && f.saved.GuardianID == guardian && f.saved.Decision == "given" {
		return f.saved.AuthorityID, nil
	}
	return value.ID{}, nil
}

func TestMayProcess(t *testing.T) {
	t.Parallel()
	mother, father, live, old := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	both := map[value.ID]value.ID{mother: live, father: live}
	agreed, withdrew := Standing{mother, live, "given"}, Standing{father, live, "withdrawn"}
	for name, c := range map[string]struct {
		standing []Standing
		current  map[value.ID]value.ID
		want     bool
	}{
		"nobody asked":                    {nil, both, false},
		"a guardian agreed":               {[]Standing{agreed}, both, true},
		"one agreed, one withdrew":        {[]Standing{agreed, withdrew}, both, false},
		"agreed under an older authority": {[]Standing{{mother, old, "given"}}, both, false},
		"agreed but lost authority":       {[]Standing{agreed}, nil, false},
		"withdrew, then lost authority":   {[]Standing{agreed, withdrew}, map[value.ID]value.ID{mother: live}, true},
	} {
		if got := MayProcess(c.standing, c.current); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestConsentRequiresApprovedRolesAndLiveAuthority(t *testing.T) {
	t.Parallel()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Write: true})
	f := &consentFixture{authority: value.NewID(), controller: value.NewID(), processor: value.NewID()}
	c := Consent{Store: f, People: f, Clock: value.FixedClock{T: time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)}}
	d := Decision{StudentID: value.NewID(), GuardianID: value.NewID(), AuthorityID: f.authority, Decision: "given", DecidedOn: value.Today(c.Clock), Evidence: "signed_form"}
	if _, err := c.Record(ctx, d, "first"); !errors.Is(err, MissingRoles) {
		t.Fatalf("missing provider: %v", err)
	}
	c.Roles = f
	if _, err := c.Record(ctx, d, "first"); !errors.Is(err, Evidence) {
		t.Fatalf("missing photo: %v", err)
	}
	d.Evidence = "witnessed_in_person"
	if _, err := c.Record(ctx, d, "first"); err != nil {
		t.Fatal(err)
	}
	check := func(student value.ID, want bool) {
		t.Helper()
		if got, err := c.HasConsent(ctx, student, d.GuardianID, "guardian_email"); err != nil || got != want {
			t.Fatalf("got %v, want %v: %v", got, want, err)
		}
	}
	check(d.StudentID, true)
	check(value.NewID(), false)
	f.authority = value.NewID()
	check(d.StudentID, false)
	if _, err := c.Record(ctx, d, "second"); !errors.Is(err, Authority) {
		t.Fatalf("replaced authority: %v", err)
	}
	d.Decision = "withdrawn"
	if _, err := c.Record(ctx, d, "third"); err != nil {
		t.Fatal(err)
	}
	f.authority = d.AuthorityID
	check(d.StudentID, false)
}
