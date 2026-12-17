package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type fakeCreditReadRepo struct {
	balance    domain.CreditBalance
	hasWallet  bool
	entries    domain.CreditEntryPage
	usageRows  []domain.UsageRow
	lastFilter domain.CreditEntryFilter
	lastCursor string
	lastLimit  int
	lastFrom   value.Date
	lastTo     value.Date
	usageCalls int
}

func (f *fakeCreditReadRepo) GetTenantBalance(_ context.Context) (domain.CreditBalance, error) {
	if !f.hasWallet {
		return domain.ZeroBalance(), nil
	}
	return f.balance, nil
}

func (f *fakeCreditReadRepo) ListTenantEntries(_ context.Context, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error) {
	f.lastFilter = filter
	f.lastCursor = cursor
	f.lastLimit = limit
	return f.entries, nil
}

func (f *fakeCreditReadRepo) ListTenantUsage(_ context.Context, from, to value.Date) ([]domain.UsageRow, error) {
	f.usageCalls++
	f.lastFrom = from
	f.lastTo = to
	return f.usageRows, nil
}

func TestCreditReadsBalance(t *testing.T) {
	t.Parallel()

	// FR-021: zero balance when no wallet exists yet.
	repo := &fakeCreditReadRepo{hasWallet: false}
	svc := NewCreditReads(repo)
	got, err := svc.Balance(t.Context())
	if err != nil {
		t.Fatalf("Balance (absent): %v", err)
	}
	if got != (domain.CreditBalance{Version: 1}) {
		t.Fatalf("Balance (absent) = %+v, want zero balance with version 1", got)
	}

	// Non-zero balance with low alert flag.
	repo.hasWallet = true
	repo.balance = domain.CreditBalance{
		Balance:         100_000,
		Reserved:        25_000,
		Available:       75_000,
		LowBalanceAlert: 80_000,
		Low:             true,
		Version:         4,
	}
	got, err = svc.Balance(t.Context())
	if err != nil {
		t.Fatalf("Balance (present): %v", err)
	}
	if got != repo.balance {
		t.Fatalf("Balance (present) = %+v, want %+v", got, repo.balance)
	}
}

func TestCreditReadsEntries(t *testing.T) {
	t.Parallel()
	d1, _ := value.ParseDate("2027-03-10")
	d2, _ := value.ParseDate("2027-03-01")

	for _, tc := range []struct {
		name      string
		filter    domain.CreditEntryFilter
		cursor    string
		limit     int
		wantLimit int
		wantErr   error
	}{
		{"defaults limit", domain.CreditEntryFilter{}, "", 0, defaultPageLimit, nil},
		{"clamps max limit", domain.CreditEntryFilter{Feature: domain.FeatureSMS}, "cur1", 500, maxPageLimit, nil},
		{"valid range", domain.CreditEntryFilter{Kind: domain.EntryKindConsume, From: &d2, To: &d1}, "cur2", 25, 25, nil},
		{"invalid feature", domain.CreditEntryFilter{Feature: "email"}, "", 10, 0, domain.ErrInvalidFilter},
		{"invalid kind", domain.CreditEntryFilter{Kind: "refund"}, "", 10, 0, domain.ErrInvalidFilter},
		{"from after to", domain.CreditEntryFilter{From: &d1, To: &d2}, "", 10, 0, domain.ErrInvalidFilter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeCreditReadRepo{entries: domain.CreditEntryPage{NextCursor: "next-tok"}}
			svc := NewCreditReads(repo)
			page, err := svc.Entries(t.Context(), tc.filter, tc.cursor, tc.limit)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Entries err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if repo.lastLimit != tc.wantLimit || repo.lastCursor != tc.cursor || page.NextCursor != "next-tok" {
				t.Fatalf("limit=%d (want %d) cursor=%q next=%q", repo.lastLimit, tc.wantLimit, repo.lastCursor, page.NextCursor)
			}
		})
	}
}

// AC-012: monthly usage per service & per unit, plus invalid-month rejection.
func TestCreditReadsUsage(t *testing.T) {
	t.Parallel()
	unitA, unitB := value.NewID(), value.NewID()

	t.Run("aggregates per service and unit with canonical order", func(t *testing.T) {
		t.Parallel()
		repo := &fakeCreditReadRepo{
			usageRows: []domain.UsageRow{
				{Feature: domain.FeatureWhatsApp, UnitID: unitA, Quantity: 10, Amount: 5_000},
				{Feature: domain.FeatureWhatsApp, UnitID: unitB, Quantity: 4, Amount: 2_000},
				{Feature: domain.FeatureSMS, UnitID: unitA, Quantity: 3, Amount: 1_050},
			},
		}
		svc := NewCreditReads(repo)
		got, err := svc.Usage(t.Context(), "2027-03")
		if err != nil {
			t.Fatalf("Usage: %v", err)
		}
		if repo.lastFrom.String() != "2027-03-01" || repo.lastTo.String() != "2027-04-01" {
			t.Fatalf("window = [%s, %s), want [2027-03-01, 2027-04-01)", repo.lastFrom, repo.lastTo)
		}
		if got.Month != "2027-03" || len(got.Services) != 3 {
			t.Fatalf("got = %+v", got)
		}
		// ai: unused, non-nil empty units
		if got.Services[0].Feature != domain.FeatureAI || got.Services[0].Quantity != 0 || got.Services[0].Amount != 0 || got.Services[0].Units == nil || len(got.Services[0].Units) != 0 {
			t.Fatalf("ai = %+v", got.Services[0])
		}
		// whatsapp: 14 qty, 7000 rupiah across 2 units
		if got.Services[1].Feature != domain.FeatureWhatsApp || got.Services[1].Quantity != 14 || got.Services[1].Amount != 7_000 || len(got.Services[1].Units) != 2 {
			t.Fatalf("whatsapp = %+v", got.Services[1])
		}
		// sms: 3 qty, 1050 rupiah in 1 unit
		if got.Services[2].Feature != domain.FeatureSMS || got.Services[2].Quantity != 3 || got.Services[2].Amount != 1_050 || len(got.Services[2].Units) != 1 {
			t.Fatalf("sms = %+v", got.Services[2])
		}
	})

	t.Run("december rolls over to next year january", func(t *testing.T) {
		t.Parallel()
		repo := &fakeCreditReadRepo{}
		svc := NewCreditReads(repo)
		if _, err := svc.Usage(t.Context(), "2027-12"); err != nil {
			t.Fatalf("Usage(2027-12): %v", err)
		}
		if repo.lastFrom.String() != "2027-12-01" || repo.lastTo.String() != "2028-01-01" {
			t.Fatalf("window = [%s, %s), want [2027-12-01, 2028-01-01)", repo.lastFrom, repo.lastTo)
		}
	})

	for _, bad := range []string{"", "2027-13", "2027-00", "0000-01", "2027-3", "2027/03", "invalid"} {
		t.Run("invalid month "+bad, func(t *testing.T) {
			t.Parallel()
			repo := &fakeCreditReadRepo{}
			svc := NewCreditReads(repo)
			if _, err := svc.Usage(t.Context(), bad); !errors.Is(err, domain.ErrInvalidMonth) {
				t.Fatalf("Usage(%q) err = %v, want ErrInvalidMonth", bad, err)
			}
			if repo.usageCalls != 0 {
				t.Fatalf("repo should not be called on invalid month")
			}
		})
	}
}

type capturingTariffRepo struct {
	fakeTariffRepo
	lastToday value.Date
	result    []domain.ServiceTariff
}

func (c *capturingTariffRepo) ListCurrentAndNext(_ context.Context, today value.Date) ([]domain.ServiceTariff, error) {
	c.lastToday = today
	return c.result, nil
}

// FR-004, FR-024, AC-009: current & next tariff selection uses Asia/Jakarta today.
func TestTariffsCurrentAndNext(t *testing.T) {
	t.Parallel()
	// 2027-03-14 17:00:00 UTC == 2027-03-15 00:00:00 Asia/Jakarta.
	clock := value.FixedClock{T: time.Date(2027, 3, 14, 17, 0, 0, 0, time.UTC)}
	dPast, _ := value.ParseDate("2027-03-05")
	dFuture, _ := value.ParseDate("2027-03-20")
	curWA := domain.CreditTariff{ID: value.NewID(), Feature: domain.FeatureWhatsApp, UnitLabel: domain.UnitMessage, UnitPrice: 500, EffectiveFrom: dPast}
	nxtWA := domain.CreditTariff{ID: value.NewID(), Feature: domain.FeatureWhatsApp, UnitLabel: domain.UnitMessage, UnitPrice: 600, EffectiveFrom: dFuture}
	nxtSMS := domain.CreditTariff{ID: value.NewID(), Feature: domain.FeatureSMS, UnitLabel: domain.UnitSegment, UnitPrice: 350, EffectiveFrom: dFuture}

	assembled := domain.AssembleServiceTariffs(
		map[domain.Feature]domain.CreditTariff{domain.FeatureWhatsApp: curWA},
		map[domain.Feature]domain.CreditTariff{domain.FeatureWhatsApp: nxtWA, domain.FeatureSMS: nxtSMS},
	)
	repo := &capturingTariffRepo{result: assembled}
	svc := NewTariffs(repo, clock)
	got, err := svc.CurrentAndNext(t.Context())
	if err != nil {
		t.Fatalf("CurrentAndNext: %v", err)
	}
	if repo.lastToday.String() != "2027-03-15" {
		t.Fatalf("today = %s, want 2027-03-15 (Asia/Jakarta)", repo.lastToday)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0].Feature != domain.FeatureAI || got[0].Current != nil || got[0].Next != nil {
		t.Fatalf("ai = %+v, want nil current & next", got[0])
	}
	if got[1].Feature != domain.FeatureWhatsApp || got[1].Current == nil || got[1].Current.UnitPrice != 500 || got[1].Next == nil || got[1].Next.UnitPrice != 600 {
		t.Fatalf("whatsapp = %+v", got[1])
	}
	if got[2].Feature != domain.FeatureSMS || got[2].Current != nil || got[2].Next == nil || got[2].Next.UnitPrice != 350 {
		t.Fatalf("sms = %+v", got[2])
	}
}

func TestPlansByID(t *testing.T) {
	t.Parallel()
	repo := newFakePlanRepo()
	plan := domain.Plan{
		ID: value.NewID(), Code: "pilot_2027", Name: "Paket Pilot",
		Term: domain.TermPilot, RatePerStudentMonth: 2500, TermMultiplierBP: 10000,
		Active: true, Version: 1,
	}
	repo.byID[plan.ID] = plan
	repo.byCode[plan.Code] = plan.ID

	svc := NewPlans(repo, nil, value.FixedClock{T: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)})
	got, err := svc.ByID(t.Context(), plan.ID)
	if err != nil || got.Code != "pilot_2027" {
		t.Fatalf("ByID = %+v, err=%v", got, err)
	}
	if _, err := svc.ByID(t.Context(), value.NewID()); !errors.Is(err, domain.ErrPlanNotFound) {
		t.Fatalf("missing ByID err = %v, want ErrPlanNotFound", err)
	}
}
