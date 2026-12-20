package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

type activationEvidence struct {
	finance.Service
	counts        importer.Completeness
	clean, refuse bool
}

func (e activationEvidence) Completeness(context.Context, value.ID) (importer.Completeness, error) {
	return e.counts, nil
}
func (activationEvidence) RegionalClearance(context.Context, value.ID, value.Date) (value.ID, error) {
	return value.NewID(), nil
}
func (activationEvidence) DeploymentClearance(context.Context, value.ID, value.ID) (value.ID, error) {
	return value.NewID(), nil
}
func (activationEvidence) Module() string { return "finance" }
func (e activationEvidence) Allow(context.Context, value.ID, value.Date) error {
	if e.refuse {
		return &entitlement.GuardRefusal{Code: "savings-not-cleared"}
	}
	return nil
}
func (e activationEvidence) HasCleanWeek(context.Context, value.ID, value.Date, value.Date) (bool, error) {
	return e.clean, nil
}

func TestActivationValidation(t *testing.T) {
	t.Parallel()
	clock := value.FixedClock{T: time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)}
	today := value.Today(clock)
	for _, tc := range []struct {
		name                                                                 string
		missing                                                              string
		lowStudents, lowGroups, another, correction, clean, override, refuse bool
		want                                                                 error
	}{
		{name: "both at threshold"},
		{name: "students below", lowStudents: true},
		{name: "classes below", lowGroups: true},
		{name: "no counts", missing: "counts", want: domain.ErrActivationUnavailable},
		{name: "no region", missing: "finance", want: domain.ErrRegional},
		{name: "no guard", missing: "guard", want: domain.ErrRegional},
		{name: "no deployment", missing: "deployment", want: domain.ErrDeployment},
		{name: "refusal despite override", override: true, refuse: true, want: domain.ErrRegional},
		{name: "missing metrics", another: true, missing: "weeks", want: domain.ErrFirstUnit},
		{name: "clean week", another: true, clean: true},
		{name: "override", another: true, override: true},
		{name: "first unit correction", correction: true},
		{name: "later correction needs proof", another: true, correction: true, want: domain.ErrFirstUnit},
		{name: "later correction with proof", another: true, correction: true, clean: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := activationEvidence{clean: tc.clean, refuse: tc.refuse, counts: importer.Completeness{StudentsSubmitted: 100, StudentsRecorded: 95, ClassGroupsSubmitted: 100, ClassGroupsRecorded: 95}}
			if tc.lowStudents {
				e.counts.StudentsRecorded--
			}
			if tc.lowGroups {
				e.counts.ClassGroupsRecorded--
			}
			s := e.service(clock, tc.missing)
			r := domain.ActivationRecord{CreateActivationRecordRequest: domain.CreateActivationRecordRequest{UnitID: value.NewID(), SignedDocumentUploadID: value.NewID(), ActivatedOn: today}}
			if tc.correction {
				id := value.NewID()
				r.Supersedes = &id
				r.SupersedeReason = "Correction of the effective date"
			}
			if tc.override {
				r.OverrideReason = "Foundation approved early activation"
			}
			var prior []PriorUnit
			if tc.another {
				prior = []PriorUnit{{ID: value.NewID(), Since: today.AddDays(-7)}}
			}
			err := s.validate(t.Context(), &r, prior)
			var incomplete *domain.Incomplete
			if tc.lowStudents || tc.lowGroups {
				if !errors.As(err, &incomplete) {
					t.Fatalf("expected incomplete counts, got %v", err)
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func (e *activationEvidence) service(clock value.Clock, missing string) Activations {
	s := Activations{Clock: clock, Imports: e, Finance: e, Guards: []entitlement.ActivationGuard{e}, Deployment: e, Weeks: e}
	switch missing {
	case "counts":
		s.Imports = nil
	case "finance":
		s.Finance = nil
	case "guard":
		s.Guards = nil
	case "deployment":
		s.Deployment = nil
	case "weeks":
		s.Weeks = nil
	}
	return s
}
