//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	pgfees "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type feeBasis struct{ rule org.FeeAuthority }

func (b feeBasis) FeeAuthority(context.Context, pgx.Tx, value.Date) (org.FeeAuthority, error) {
	return b.rule, nil
}
func (b feeBasis) Year(context.Context, pgx.Tx, value.ID) (a.FeeYear, error) {
	return a.FeeYear{Start: "2026-07-01", End: "2027-06-30", Status: "active", Semesters: [][2]string{{"2026-07-01", "2026-12-31"}, {"2027-01-01", "2027-06-30"}}}, nil
}
func (b feeBasis) Child(context.Context, pgx.Tx, value.ID, value.ID, value.Date) (pgfees.FeePupil, error) {
	return pgfees.FeePupil{Display: "Murid Uji", Permitted: true, Active: true}, nil
}

type feeAudit struct{ cashAudit }

func (feeAudit) RecordRead(context.Context, audit.Read) error { return nil }

type feeFixture struct {
	reconcileURL, workerURL string
	ctx                     context.Context
	repo                    *pgfees.FeeRepository
	maker, checker          a.FeeCommand
	plan, student           value.ID
	owner, app              *pgxpool.Pool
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
	return &feeFixture{ctx: ctx, repo: &pgfees.FeeRepository{SavingsRepository: r, Basis: feeBasis{rule}}, maker: a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}, checker: a.FeeCommand{Subject: value.NewID(), Staff: value.NewID()}, student: value.NewID(), owner: d.Owner, app: p, reconcileURL: d.ReconcileURL, workerURL: d.WorkerURL}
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

// charge publishes a plan of this amount and bills the pupil for December. It returns the bill.
func (f *feeFixture) charge(t *testing.T, amount value.Rupiah) value.ID {
	t.Helper()
	day := int32(1)
	var p a.FeePlan
	f.call(t, f.maker, "createFeePlan", value.ID{}, 0, a.FeePlanCreate{Kind: "spp", FeeCode: "spp", Title: "SPP", Amount: amount, SchoolYearID: value.NewID(), Schedule: a.FeeSchedule{OpensOn: "2026-07-01", ClosesOn: "2027-06-30", EligibilityDay: &day, DueDay: &day}}, &p, nil)
	f.plan = p.ID
	f.call(t, f.checker, "publishFeePlan", p.ID, p.Version, nil, nil, nil)
	_, issue := f.previewRun(t, []value.ID{f.student})
	var run a.FeeBillRun
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, &run, nil)
	return run.InvoiceIDs[0]
}

// on is the same unit on another day of December 2026.
func (f *feeFixture) on(day int) *feeFixture {
	later, repo := *f, *f.repo
	repo.SavingsRepository = pgfees.NewSavingsRepository(f.app, value.FixedClock{T: time.Date(2026, 12, day, 2, 0, 0, 0, time.UTC)})
	repo.Audit = f.repo.Audit
	later.repo = &repo
	return &later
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
	var waiting a.FeeReliefPage
	f.call(t, f.checker, "listFeeReliefs", value.ID{}, 0, a.FeeReliefQuery{Limit: 50, Status: "proposed"}, &waiting, nil)
	if len(waiting.Items) != 1 || waiting.Items[0].ID != r.ID {
		t.Fatalf("a revocation waiting for a decision is missing from the principal's queue: %+v", waiting)
	}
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

func (f *feeFixture) bill(t *testing.T) a.FeeBillRun {
	t.Helper()
	f.publish(t)
	due := "2026-12-15"
	in := a.FeeBillSelection{FeePlanID: f.plan, ScopeMode: "students", StudentIDs: []value.ID{f.student}, Occurrence: "2026-12", DueOn: &due}
	var p a.FeeBillPreview
	f.call(t, f.maker, "previewFeeBillRun", value.ID{}, 0, in, &p, nil)
	if !p.Ready || p.TotalNetAmount != 150003 {
		t.Fatal("preview totals")
	}
	issue := a.FeeBillIssue{FeePlanID: f.plan, PreviewID: p.PreviewID, PreviewDigest: p.PreviewDigest, Occurrence: in.Occurrence}
	f.call(t, f.checker, "issueFeeBillRun", value.ID{}, 0, issue, nil, stale)
	var r a.FeeBillRun
	c := f.maker
	c.Key = "bill"
	f.call(t, c, "issueFeeBillRun", value.ID{}, 0, issue, &r, nil)
	id := r.ID
	f.call(t, c, "issueFeeBillRun", value.ID{}, 0, issue, &r, nil)
	if r.ID != id || len(r.InvoiceIDs) != 1 || r.BilledAmount != 150003 {
		t.Fatal("bill replay")
	}
	f.call(t, f.maker, "issueFeeBillRun", value.ID{}, 0, issue, nil, stale)
	f.call(t, f.maker, "previewFeeBillRun", value.ID{}, 0, in, &p, nil)
	if p.Ready || p.AlreadyBilledCount != 1 {
		t.Fatal("rebilling")
	}
	if f.invoice(t, r.InvoiceIDs[0]).Balance != 150003 {
		t.Fatal("invoice balance")
	}
	return r
}

const stale a.FeeError = "preview-stale"

func TestFeeBillReplay(t *testing.T) { newFees(t).bill(t) }

func (feeBasis) MaySeeFeeBalances(context.Context, pgx.Tx, value.ID, value.ID) (bool, error) {
	return true, nil
}
func (f *feeFixture) invoice(t *testing.T, id value.ID) a.FeeInvoice {
	t.Helper()
	c := f.maker
	c.Operation = "getFeeInvoice"
	c.Permission = "finance.fee_invoice.read"
	c.Read = true
	c.Target = id
	data, e := f.repo.ExecuteFee(f.ctx, c)
	var i a.FeeInvoice
	if e != nil || json.Unmarshal(data, &i) != nil {
		t.Fatal("invoice read", e)
	}
	return i
}
