package application

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

// ValidateActivation runs after replay detection, under the unit and foundation locks.
type ValidateActivation func(context.Context, *domain.ActivationRecord, []PriorUnit) error
type PriorUnit struct {
	ID    value.ID
	Since value.Date
}

type ActivationStore interface {
	Append(context.Context, string, domain.ActivationRecord, ValidateActivation) (domain.ActivationRecord, bool, error)
	List(context.Context, value.ID, string, int) (domain.ActivationRecordPage, error)
}

type Deployment interface {
	DeploymentClearance(context.Context, value.ID, value.ID) (value.ID, error)
}

type Activations struct {
	Store      ActivationStore
	Clock      value.Clock
	Imports    importer.Service
	Finance    finance.Service
	Weeks      finance.CleanWeeks
	Deployment Deployment
	Guards     []entitlement.ActivationGuard
}

func (s *Activations) Create(ctx context.Context, actor value.ID, key string, request domain.CreateActivationRecordRequest) (domain.ActivationRecord, bool, error) {
	r := domain.ActivationRecord{CreateActivationRecordRequest: request, ActivationFacts: domain.ActivationFacts{RecordedBy: actor}}
	if key == "" || actor == (value.ID{}) {
		return domain.ActivationRecord{}, false, domain.ErrInvalidActivation
	}
	return s.Store.Append(ctx, key, r, s.validate)
}

func (s *Activations) validate(ctx context.Context, r *domain.ActivationRecord, prior []PriorUnit) error {
	if err := r.Validate(value.Today(s.Clock)); err != nil {
		return err
	}
	if s.Imports == nil {
		return domain.ErrActivationUnavailable
	}
	counts, err := s.Imports.Completeness(ctx, r.UnitID)
	if err != nil {
		return fmt.Errorf("activation counts: %w", err)
	}
	r.StudentsSubmitted, r.StudentsRecorded = counts.StudentsSubmitted, counts.StudentsRecorded
	r.ClassGroupsSubmitted, r.ClassGroupsRecorded = counts.ClassGroupsSubmitted, counts.ClassGroupsRecorded
	if err := r.CheckCounts(); err != nil {
		return err
	}
	if err := s.approvals(ctx, r); err != nil {
		return err
	}
	if len(prior) == 0 || r.OverrideReason != "" {
		return nil
	}
	if s.Weeks != nil {
		for _, u := range prior {
			clean, err := s.Weeks.HasCleanWeek(ctx, u.ID, u.Since, r.ActivatedOn)
			if err != nil {
				return fmt.Errorf("check clean week: %w", err)
			}
			if clean {
				return nil
			}
		}
	}
	return domain.ErrFirstUnit
}

func (s *Activations) approvals(ctx context.Context, r *domain.ActivationRecord) error {
	if s.Finance == nil {
		return domain.ErrRegional
	}
	regional, err := s.Finance.RegionalClearance(ctx, r.UnitID, r.ActivatedOn)
	if err != nil || regional == (value.ID{}) {
		return domain.ErrRegional
	}
	guarded := false
	for _, guard := range s.Guards {
		if guard.Module() == "finance" {
			guarded = true
			if err := guard.Allow(ctx, r.UnitID, r.ActivatedOn); err != nil {
				return domain.ErrRegional
			}
		}
	}
	if !guarded {
		return domain.ErrRegional
	}
	if s.Deployment == nil {
		return domain.ErrDeployment
	}
	evidence, err := s.Deployment.DeploymentClearance(ctx, r.FoundationID, r.UnitID)
	if err != nil || evidence == (value.ID{}) {
		return domain.ErrDeployment
	}
	r.RegionalCheckID, r.DeploymentEvidenceID = regional, evidence
	return nil
}
