//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/jackc/pgx/v5"
	"testing"
	"time"
)

type feeBasis struct{ rule org.FeeAuthority }

func (b feeBasis) FeeAuthority(context.Context, pgx.Tx, value.Date) (org.FeeAuthority, error) {
	return b.rule, nil
}
func (b feeBasis) Year(context.Context, pgx.Tx, value.ID) (a.FeeYear, error) {
	return a.FeeYear{Start: "2026-07-01", End: "2027-06-30", Status: "active", Semesters: [][2]string{{"2026-07-01", "2026-12-31"}, {"2027-01-01", "2027-06-30"}}}, nil
}
func (b feeBasis) Child(context.Context, pgx.Tx, value.ID, value.ID, value.Date) (pgfees.FeePupil, error) {
	return pgfees.FeePupil{Permitted: true, Active: true}, nil
}

type feeAudit struct{ cashAudit }

func (feeAudit) RecordRead(context.Context, audit.Read) error { return nil }

type feeFixture struct {
	ctx            context.Context
	repo           *pgfees.FeeRepository
	maker, checker a.FeeCommand
	plan, student  value.ID
}

func newFees(t *testing.T) *feeFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
	p, e := db.OpenPool(ctx, d.AppURL, "finance", 5)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(p.Close)
	clock := value.FixedClock{T: time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)}
	r := pgfees.NewSavingsRepository(p, clock)
	r.Audit = feeAudit{}
	rule := org.FeeAuthority{AuthorityRecordID: value.NewID(), Revision: 1, Ownership: "private", EducationStream: "sekolah", ReliefApproved: true, CustodyApproved: true, AllowedFeeKinds: []string{"spp"}, ValidFrom: value.Today(clock).AddDays(-300), ValidThrough: value.Today(clock).AddDays(300)}
	return &feeFixture{ctx: ctx, repo: &pgfees.FeeRepository{SavingsRepository: r, Basis: feeBasis{rule}}, maker: a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}, checker: a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}, student: value.NewID()}
}
func (f *feeFixture) call(t *testing.T, c a.FeeCommand, op string, id value.ID, v int32, in, out any, want error) {
	t.Helper()
	c.Target = id
	c.Version = v
	c.Operation = op
	c.Permission = "finance.fee_plan.create"
	c.Input = in
	if c.Key == "" {
		c.Key = value.NewID().String()
	}
	raw, e := f.repo.ExecuteFee(f.ctx, c)
	if !errors.Is(e, want) {
		t.Fatalf("%s: %v want %v", op, e, want)
	}
	if out != nil && e == nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatal(err)
		}
	}
}
func (f *feeFixture) publish(t *testing.T) {
	t.Helper()
	day := int32(1)
	plan := a.FeePlanCreate{Kind: "spp", FeeCode: "spp", Title: "SPP", Amount: 150003, SchoolYearID: value.NewID(), Schedule: a.FeeSchedule{OpensOn: "2026-07-01", ClosesOn: "2027-06-30", EligibilityDay: &day, DueDay: &day}}
	var p a.FeePlan
	c := f.maker
	c.Key = "draft"
	f.call(t, c, "createFeePlan", value.ID{}, 0, plan, &p, nil)
	f.plan = p.ID
	f.call(t, c, "createFeePlan", value.ID{}, 0, plan, &p, nil)
	if p.ID != f.plan || p.Status != "draft" {
		t.Fatal("draft replay")
	}
	f.call(t, f.maker, "createFeePlan", value.ID{}, 0, plan, nil, a.FeeError("plan-scope-overlap"))
	c = f.checker
	c.Staff = f.maker.Staff
	f.call(t, c, "publishFeePlan", p.ID, 1, nil, nil, a.FeeMaker)
	f.call(t, f.checker, "publishFeePlan", p.ID, 1, nil, &p, nil)
	if p.Status != "published" || p.Version != 2 {
		t.Fatal("publication")
	}
}
func TestFeePlanReliefWorkflow(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	bp := int32(2500)
	in := a.FeeReliefCreate{FeePlanID: f.plan, StudentID: f.student, FromOccurrence: "2026-07", ThroughOccurrence: "2027-06", Terms: a.FeeReliefTerms{Mode: "rate", BasisPoints: &bp}, EvidenceReference: "REF", Reason: "sibling"}
	var r a.FeeRelief
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, in, &r, nil)
	d := a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}
	f.call(t, f.maker, "decideFeeRelief", r.ID, 1, d, nil, a.FeeMaker)
	f.call(t, f.checker, "decideFeeRelief", r.ID, 1, d, &r, nil)
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, in, nil, a.FeeConflict)
	rev := a.FeeReliefRevokeCreate{EffectiveFromOccurrence: "2027-01", Reason: "sibling_left", EvidenceReference: "REF2"}
	f.call(t, f.maker, "proposeFeeReliefRevocation", r.ID, 2, rev, &r, nil)
	f.call(t, f.checker, "decideFeeReliefRevocation", r.ID, 3, d, &r, nil)
	if r.Status != "partially_revoked" {
		t.Fatal(r.Status)
	}
	in.FromOccurrence = "2027-01"
	f.call(t, f.maker, "proposeFeeRelief", value.ID{}, 0, in, nil, nil)
}

func TestFeeReadOnlyScope(t *testing.T) {
	f := newFees(t)
	f.publish(t)
	s, _ := tenancy.From(f.ctx)
	s.Write = false
	f.ctx = tenancy.With(f.ctx, s)
	c := f.maker
	c.Operation = "listFeePlans"
	c.Permission = "finance.fee_plan.read"
	c.Read = true
	c.Input = a.FeePlanQuery{Limit: 20}
	data, e := f.repo.ExecuteFee(f.ctx, c)
	var page a.FeePlanPage
	if e != nil || json.Unmarshal(data, &page) != nil || len(page.Items) != 1 || page.Items[0].ID != f.plan {
		t.Fatal("scoped history", e)
	}
}
