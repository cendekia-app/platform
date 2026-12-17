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

type fakeTariffRepo struct {
	existing  map[string]bool
	audits    []domain.AuditRecord
	lastActor string
	lastFeat  domain.Feature
	lastLimit int
}

func newFakeTariffRepo() *fakeTariffRepo {
	return &fakeTariffRepo{existing: map[string]bool{}}
}

func (f *fakeTariffRepo) ListTariffs(_ context.Context, feature domain.Feature, _ string, limit int) (domain.CreditTariffPage, error) {
	f.lastFeat = feature
	f.lastLimit = limit
	return domain.CreditTariffPage{Items: []domain.CreditTariff{}}, nil
}

func (f *fakeTariffRepo) ListCurrentAndNext(_ context.Context, _ value.Date) ([]domain.ServiceTariff, error) {
	return domain.AssembleServiceTariffs(nil, nil), nil
}

func (f *fakeTariffRepo) CreateTariff(_ context.Context, tariff domain.CreditTariff, createdBy string, _ time.Time, rec domain.AuditRecord) (domain.CreditTariff, error) {
	key := string(tariff.Feature) + "|" + tariff.EffectiveFrom.String()
	if f.existing[key] {
		return domain.CreditTariff{}, domain.ErrTariffExists
	}
	f.existing[key] = true
	f.lastActor = createdBy
	f.audits = append(f.audits, rec)
	return tariff, nil
}

// AC-009 & AC-011: effective date must be strictly after today in Asia/Jakarta,
// duplicate (feature, date) is refused, and accepted tariffs emit one audit entry.
func TestTariffsCreate(t *testing.T) {
	t.Parallel()
	// 2027-01-01 17:00:00 UTC == 2027-01-02 00:00:00 Asia/Jakarta.
	clock := value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}
	ctx := tenancy.WithActor(t.Context(), tenancy.Actor{Kind: tenancy.ActorUser, Subject: "console-staff-2"})

	mustDate := func(s string) value.Date {
		d, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	for _, tc := range []struct {
		name    string
		in      CreateTariffInput
		seed    bool
		wantErr error
	}{
		{
			name: "yesterday in Jakarta is refused",
			in: CreateTariffInput{
				Feature: domain.FeatureSMS, UnitLabel: domain.UnitSegment, UnitPrice: 350,
				EffectiveFrom: mustDate("2027-01-01"),
			},
			wantErr: domain.ErrEffectiveDatePassed,
		},
		{
			name: "today in Jakarta is refused even when yesterday in UTC",
			in: CreateTariffInput{
				Feature: domain.FeatureSMS, UnitLabel: domain.UnitSegment, UnitPrice: 350,
				EffectiveFrom: mustDate("2027-01-02"),
			},
			wantErr: domain.ErrEffectiveDatePassed,
		},
		{
			name: "tomorrow in Jakarta succeeds and records audit",
			in: CreateTariffInput{
				Feature: domain.FeatureSMS, UnitLabel: domain.UnitSegment, UnitPrice: 350,
				EffectiveFrom: mustDate("2027-01-03"),
			},
		},
		{
			name: "duplicate service and date is refused",
			in: CreateTariffInput{
				Feature: domain.FeatureWhatsApp, UnitLabel: domain.UnitMessage, UnitPrice: 500,
				EffectiveFrom: mustDate("2027-01-05"),
			},
			seed:    true,
			wantErr: domain.ErrTariffExists,
		},
		{
			name: "zero unit price is rejected",
			in: CreateTariffInput{
				Feature: domain.FeatureAI, UnitLabel: domain.Unit1kTokens, UnitPrice: 0,
				EffectiveFrom: mustDate("2027-01-03"),
			},
			wantErr: domain.ErrInvalidTariff,
		},
		{
			name: "unknown feature is rejected",
			in: CreateTariffInput{
				Feature: "email", UnitLabel: domain.UnitMessage, UnitPrice: 100,
				EffectiveFrom: mustDate("2027-01-03"),
			},
			wantErr: domain.ErrInvalidTariff,
		},
		{
			name: "unknown unit label is rejected",
			in: CreateTariffInput{
				Feature: domain.FeatureAI, UnitLabel: "page", UnitPrice: 100,
				EffectiveFrom: mustDate("2027-01-03"),
			},
			wantErr: domain.ErrInvalidTariff,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFakeTariffRepo()
			if tc.seed {
				repo.existing[string(tc.in.Feature)+"|"+tc.in.EffectiveFrom.String()] = true
			}
			svc := NewTariffs(repo, clock)
			got, err := svc.Create(ctx, tc.in)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got err %v, want %v", err, tc.wantErr)
				}
				if len(repo.audits) != 0 {
					t.Fatalf("failed create recorded %d audits", len(repo.audits))
				}
				return
			}
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if got.ID == (value.ID{}) || got.UnitPrice != tc.in.UnitPrice || repo.lastActor != "console-staff-2" {
				t.Fatalf("got %+v actor=%q", got, repo.lastActor)
			}
			if len(repo.audits) != 1 {
				t.Fatalf("got %d audits, want 1", len(repo.audits))
			}
			rec := repo.audits[0]
			if rec.Action != "billing.tariff.create" || rec.TargetType != "billing.credit_tariff" || rec.TargetID != got.ID {
				t.Fatalf("audit = %+v", rec)
			}
			if len(rec.Changes) != 4 {
				t.Fatalf("got %d changes, want 4", len(rec.Changes))
			}
		})
	}
}

func TestTariffsList(t *testing.T) {
	t.Parallel()
	repo := newFakeTariffRepo()
	svc := NewTariffs(repo, value.FixedClock{})

	if _, err := svc.List(t.Context(), "email", "", 10); !errors.Is(err, domain.ErrInvalidTariff) {
		t.Fatalf("invalid feature: got %v, want ErrInvalidTariff", err)
	}
	if _, err := svc.List(t.Context(), domain.FeatureAI, "", 0); err != nil {
		t.Fatalf("List: %v", err)
	}
	if repo.lastFeat != domain.FeatureAI || repo.lastLimit != 50 {
		t.Fatalf("got feat=%q limit=%d", repo.lastFeat, repo.lastLimit)
	}
}
