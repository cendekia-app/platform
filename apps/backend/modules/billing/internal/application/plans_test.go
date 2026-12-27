package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type fakePlanRepo struct {
	byID       map[value.ID]domain.Plan
	byCode     map[string]value.ID
	audits     []domain.AuditRecord
	lastActor  string
	lastLimit  int
	lastCursor string
	listPage   domain.PlanPage
}

func newFakePlanRepo() *fakePlanRepo {
	return &fakePlanRepo{
		byID:   map[value.ID]domain.Plan{},
		byCode: map[string]value.ID{},
	}
}

func (f *fakePlanRepo) ListPlans(_ context.Context, cursor string, limit int) (domain.PlanPage, error) {
	f.lastCursor = cursor
	f.lastLimit = limit
	return f.listPage, nil
}

func (f *fakePlanRepo) GetPlanByID(_ context.Context, id value.ID) (domain.Plan, error) {
	p, ok := f.byID[id]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	return p, nil
}

func (f *fakePlanRepo) GetPlanByCode(_ context.Context, code string) (domain.Plan, error) {
	id, ok := f.byCode[code]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	return f.byID[id], nil
}

func (f *fakePlanRepo) CreatePlan(_ context.Context, plan domain.Plan, createdBy string, _ time.Time, rec domain.AuditRecord) (domain.Plan, error) {
	if _, exists := f.byCode[plan.Code]; exists {
		return domain.Plan{}, domain.ErrPlanExists
	}
	f.byID[plan.ID] = plan
	f.byCode[plan.Code] = plan.ID
	f.lastActor = createdBy
	f.audits = append(f.audits, rec)
	return plan, nil
}

func (f *fakePlanRepo) UpdatePlan(_ context.Context, id value.ID, expectedVersion int32, next domain.Plan, _ time.Time, rec domain.AuditRecord) (domain.Plan, error) {
	cur, ok := f.byID[id]
	if !ok {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	if cur.Version != expectedVersion {
		return domain.Plan{}, domain.VersionConflictError{CurrentVersion: cur.Version}
	}
	f.byID[id] = next
	f.audits = append(f.audits, rec)
	return next, nil
}

type fakePlanUsage struct {
	used map[string]bool
}

func (u fakePlanUsage) InUse(_ context.Context, code string) (bool, error) {
	return u.used[code], nil
}

func TestPlansCreate(t *testing.T) {
	t.Parallel()
	fixed := value.FixedClock{T: time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC)}
	ctx := tenancy.WithActor(t.Context(), tenancy.Actor{Kind: tenancy.ActorUser, Subject: "console-staff-1"})

	valid := CreatePlanInput{
		Code:                "pilot_2027",
		Name:                "Paket Uji Coba 2027",
		Term:                domain.TermPilot,
		RatePerStudentMonth: 2500,
		TermMultiplierBP:    10000,
		UnitFloorMonth:      100000,
		OnboardingFee:       0,
		Active:              true,
	}

	t.Run("creates at version 1 and records platform audit", func(t *testing.T) {
		t.Parallel()
		repo := newFakePlanRepo()
		svc := NewPlans(repo, nil, fixed)
		got, err := svc.Create(ctx, valid)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if got.Version != 1 || got.ID == (value.ID{}) || got.Code != valid.Code || repo.lastActor != "console-staff-1" {
			t.Fatalf("got %+v actor=%q", got, repo.lastActor)
		}
		if len(repo.audits) != 1 {
			t.Fatalf("got %d audit records, want 1", len(repo.audits))
		}
		rec := repo.audits[0]
		if rec.Action != "billing.plan.create" || rec.TargetType != "billing.plan" || rec.TargetID != got.ID {
			t.Fatalf("audit record = %+v", rec)
		}
		if len(rec.Changes) != 9 {
			t.Fatalf("got %d audit changes, want 9", len(rec.Changes))
		}
		if _, err := svc.Create(ctx, valid); !errors.Is(err, domain.ErrPlanExists) {
			t.Fatalf("duplicate code: got %v, want ErrPlanExists", err)
		}
		if len(repo.audits) != 1 {
			t.Fatalf("duplicate create should not append audit, got %d", len(repo.audits))
		}
	})

	for _, tc := range []struct {
		name   string
		mutate func(*CreatePlanInput)
	}{
		{"invalid code uppercase", func(in *CreatePlanInput) { in.Code = "Pilot" }},
		{"empty name", func(in *CreatePlanInput) { in.Name = "" }},
		{"unknown term", func(in *CreatePlanInput) { in.Term = "monthly" }},
		{"negative rate", func(in *CreatePlanInput) { in.RatePerStudentMonth = -1 }},
		{"zero multiplier", func(in *CreatePlanInput) { in.TermMultiplierBP = 0 }},
		{"negative floor", func(in *CreatePlanInput) { in.UnitFloorMonth = -1 }},
		{"negative onboarding", func(in *CreatePlanInput) { in.OnboardingFee = -1 }},
	} {
		t.Run("validation/"+tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakePlanRepo()
			svc := NewPlans(repo, nil, fixed)
			in := valid
			tc.mutate(&in)
			if _, err := svc.Create(ctx, in); !errors.Is(err, domain.ErrInvalidPlan) {
				t.Fatalf("got %v, want ErrInvalidPlan", err)
			}
			if len(repo.audits) != 0 {
				t.Fatalf("invalid create recorded %d audits", len(repo.audits))
			}
		})
	}
}

// AC-009 & AC-011: plan-in-use blocks price/term edits while allowing name/active,
// and every accepted write produces one audit record with old -> new values.
func TestPlansUpdate(t *testing.T) {
	t.Parallel()
	fixed := value.FixedClock{T: time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC)}
	base := domain.Plan{
		ID:                  value.NewID(),
		Code:                "tahunan_2027",
		Name:                "Paket Tahunan",
		Term:                domain.TermOneYear,
		RatePerStudentMonth: 5000,
		TermMultiplierBP:    9000,
		UnitFloorMonth:      250000,
		OnboardingFee:       100000,
		Active:              true,
		Version:             1,
	}

	strPtr := func(s string) *string { return &s }
	boolPtr := func(b bool) *bool { return &b }
	rpPtr := func(r value.Rupiah) *value.Rupiah { return &r }
	i32Ptr := func(v int32) *int32 { return &v }

	for _, tc := range []struct {
		name        string
		inUse       bool
		version     int32
		patch       domain.PlanPatch
		wantErr     error
		wantChanges int
	}{
		{
			name:        "unused plan can change rate and name",
			inUse:       false,
			version:     1,
			patch:       domain.PlanPatch{Name: strPtr("Paket Tahunan Baru"), RatePerStudentMonth: rpPtr(6000)},
			wantChanges: 2,
		},
		{
			name:        "in-use plan can change name and active",
			inUse:       true,
			version:     1,
			patch:       domain.PlanPatch{Name: strPtr("Paket Tahunan 2027"), Active: boolPtr(false)},
			wantChanges: 2,
		},
		{
			name:    "in-use plan refuses rate change",
			inUse:   true,
			version: 1,
			patch:   domain.PlanPatch{RatePerStudentMonth: rpPtr(6000)},
			wantErr: domain.ErrPlanInUse,
		},
		{
			name:    "in-use plan refuses term change",
			inUse:   true,
			version: 1,
			patch:   domain.PlanPatch{Term: strPtr(domain.TermTwoYears)},
			wantErr: domain.ErrPlanInUse,
		},
		{
			name:    "in-use plan refuses multiplier change",
			inUse:   true,
			version: 1,
			patch:   domain.PlanPatch{TermMultiplierBP: i32Ptr(8500)},
			wantErr: domain.ErrPlanInUse,
		},
		{
			name:    "in-use plan refuses floor change",
			inUse:   true,
			version: 1,
			patch:   domain.PlanPatch{UnitFloorMonth: rpPtr(300000)},
			wantErr: domain.ErrPlanInUse,
		},
		{
			name:    "in-use plan refuses onboarding fee change",
			inUse:   true,
			version: 1,
			patch:   domain.PlanPatch{OnboardingFee: rpPtr(200000)},
			wantErr: domain.ErrPlanInUse,
		},
		{
			name:    "stale version returns version conflict",
			inUse:   false,
			version: 2,
			patch:   domain.PlanPatch{Active: boolPtr(false)},
			wantErr: domain.ErrPlanVersionConflict,
		},
		{
			name:    "empty patch is rejected",
			inUse:   false,
			version: 1,
			patch:   domain.PlanPatch{},
			wantErr: domain.ErrInvalidPlan,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakePlanRepo()
			repo.byID[base.ID] = base
			repo.byCode[base.Code] = base.ID
			svc := NewPlans(repo, fakePlanUsage{used: map[string]bool{base.Code: tc.inUse}}, fixed)

			got, err := svc.Update(t.Context(), base.ID, tc.version, tc.patch)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got err %v, want %v", err, tc.wantErr)
				}
				if errors.Is(tc.wantErr, domain.ErrPlanVersionConflict) {
					var vc domain.VersionConflictError
					if !errors.As(err, &vc) || vc.CurrentVersion != base.Version {
						t.Fatalf("expected CurrentVersion=%d, got %v", base.Version, err)
					}
				}
				if len(repo.audits) != 0 {
					t.Fatalf("failed update recorded %d audits", len(repo.audits))
				}
				return
			}
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if got.Version != base.Version+1 {
				t.Fatalf("version = %d, want %d", got.Version, base.Version+1)
			}
			if len(repo.audits) != 1 {
				t.Fatalf("got %d audits, want 1", len(repo.audits))
			}
			rec := repo.audits[0]
			if rec.Action != "billing.plan.update" || rec.TargetType != "billing.plan" || rec.TargetID != base.ID {
				t.Fatalf("audit = %+v", rec)
			}
			if len(rec.Changes) != tc.wantChanges {
				t.Fatalf("got %d changes (%+v), want %d", len(rec.Changes), rec.Changes, tc.wantChanges)
			}
		})
	}
}

func TestPlansByCodeAndList(t *testing.T) {
	t.Parallel()
	repo := newFakePlanRepo()
	p := domain.Plan{ID: value.NewID(), Code: "pilot_2027", Name: "Uji Coba", Term: domain.TermPilot, TermMultiplierBP: 10000, Version: 1}
	repo.byID[p.ID] = p
	repo.byCode[p.Code] = p.ID
	svc := NewPlans(repo, nil, value.FixedClock{})

	got, err := svc.ByCode(t.Context(), "pilot_2027")
	if err != nil || got != p {
		t.Fatalf("ByCode found: got %+v err=%v", got, err)
	}
	if _, err := svc.ByCode(t.Context(), "missing"); !errors.Is(err, domain.ErrPlanNotFound) {
		t.Fatalf("ByCode missing: got %v, want ErrPlanNotFound", err)
	}
	if _, err := svc.ByCode(t.Context(), ""); !errors.Is(err, domain.ErrPlanNotFound) {
		t.Fatalf("ByCode empty: got %v, want ErrPlanNotFound", err)
	}

	_, _ = svc.List(t.Context(), "cur", 0)
	if repo.lastLimit != 50 || repo.lastCursor != "cur" {
		t.Fatalf("default limit=%d cursor=%q", repo.lastLimit, repo.lastCursor)
	}
	_, _ = svc.List(t.Context(), "", 500)
	if repo.lastLimit != 200 {
		t.Fatalf("clamped limit=%d, want 200", repo.lastLimit)
	}
}
