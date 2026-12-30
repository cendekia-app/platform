package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// FeeBasis must lock the year, placement and processing permission through commit.
// Absent signed unit policy or roster evidence never implies authorisation.
type FeeBasis interface {
	org.FeeAuthorityReader
	Year(context.Context, pgx.Tx, value.ID) (a.FeeYear, error)
	Child(context.Context, pgx.Tx, value.ID, value.ID, value.Date) (FeePupil, error)
}
type FeePupil struct {
	Display                           string
	Grade, AdmissionYear              value.ID
	Active, FirstAdmission, Permitted bool
	AdmissionUnknown                  bool // neither an admission nor a re-enrolment fee can be billed
	EnrolledOn                        value.Date
	Revision                          int64
}

// billingNames maps pupils to their names and leaves out a pupil whose data may not be used for billing.
type billingNames interface {
	BillingNames(context.Context, pgx.Tx, []value.ID) (map[value.ID]string, error)
}

// feeNames maps pupils to their names; a pupil the unit may not see is left out.
type feeNames interface {
	Names(context.Context, []value.ID) (map[value.ID]string, error)
}

type FeeRepository struct {
	Links GuardianLinks
	*SavingsRepository
	Basis FeeBasis
	Desk  FeeDesk
}
type feeTx struct {
	*FeeRepository
	tx      pgx.Tx
	c       a.FeeCommand
	today   value.Date
	targets []value.ID
	hidden  blindFees
}

func (r *FeeRepository) ExecuteFee(ctx context.Context, c a.FeeCommand) (json.RawMessage, error) {
	s, ok := tenancy.From(ctx)
	if !ok || !validFeeScope(c, s) {
		return nil, a.FeeForbidden
	}
	if r.Audit == nil {
		return nil, a.FeeDependency
	}
	if !c.Read && c.Key == "" && c.Operation != "updateFeePlan" {
		return nil, a.FeeInvalid
	}
	f := feeTx{FeeRepository: r, c: c, today: value.Today(r.clock)}
	var result json.RawMessage
	transaction := r.write
	// Showing a principal the expected amount records their exclusion from a recount.
	if c.Read && (!s.Write || c.Operation != "listFeeHandovers") {
		transaction = r.read
	}
	i := strings.LastIndexByte(c.Permission, '.')
	if i <= 0 {
		return nil, a.FeeForbidden
	}
	target := c.Permission[:i]
	err := transaction(ctx, func(tx pgx.Tx) error {
		f.tx = tx
		if err := f.prepare(ctx, s); err != nil {
			return err
		}
		return f.run(ctx, target, &result)
	})
	if err != nil {
		return nil, err
	}
	if c.Read && r.Audit.RecordRead(ctx, audit.Read{Operation: c.Operation, Purpose: "view", TargetType: target, TargetIDs: f.targets, TargetCount: int32(min(len(f.targets), math.MaxInt32))}) != nil {
		return nil, a.FeeError("audit-unavailable")
	}
	return result, nil
}
func guardianRequest(c a.FeeCommand) bool {
	return c.Read && strings.HasPrefix(c.Permission, "finance.guardian_fee_") && (c.Operation == "listGuardianFeeInvoices" || c.Operation == "listGuardianFeeReceipts" || c.Operation == "getGuardianFeeReceipt")
}
func validFeeScope(c a.FeeCommand, s tenancy.Scope) bool {
	return s.Unit != (value.ID{}) && len(s.Units) == 0 && (c.Read || s.Write) && (guardianRequest(c) || c.Staff != (value.ID{})) && c.Subject != (value.ID{})
}
func (f *feeTx) prepare(ctx context.Context, s tenancy.Scope) error {
	c, tx := f.c, f.tx
	if guardianRequest(c) {
		return nil
	}
	// A read must see the same cash trail as the records it filters. Writers also serialize absent rows (e.g. competing plans).
	lock := "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))"
	if c.Read {
		lock = "SELECT pg_advisory_xact_lock_shared(hashtextextended($1, 0))"
	}
	if _, e := tx.Exec(ctx, lock, "finance.fees/"+s.Unit.String()); e != nil {
		return feeStorageError("prepare", e)
	}
	switch c.Operation {
	case "listFeeInvoices", "getFeeInvoice", "listFeeReceipts", "getFeeReceipt", "listFeePayments",
		"recordFeePayment", "recordFeePaymentSession", "recordFeeContribution", "recordFeeDeposit",
		"listFeeCorrections", "decideFeeCorrection", "proposeFeeCorrection", "getFeeAging", "getFeeMonthlySummary",
		"importFeeStatement", "confirmFeeStatementLine", "listFeeStatementLines", "listGatewayPayments",
		"listCollectionRefunds", "createCollectionRefund", "decideCollectionRefund", "listGatewaySettlements", "listGatewayReconciliations", "retryGatewayReconciliation":
		return f.visible(ctx)
	}
	return nil
}
func (f *feeTx) run(ctx context.Context, target string, result *json.RawMessage) error {
	c, tx := f.c, f.tx
	raw, e := json.Marshal(c)
	if e != nil {
		return feeStorageError("run", e)
	}
	digest := sha256.Sum256(raw)
	if c.Key != "" {
		var old []byte
		e = tx.QueryRow(ctx, "SELECT fingerprint,response FROM fee_command WHERE subject=$1 AND command_key=$2", c.Subject, c.Key).Scan(&old, result)
		if e == nil {
			if !bytes.Equal(digest[:], old) {
				return a.FeeError("idempotency-conflict")
			}
			if slices.Contains(f.hidden.corrections, c.Target) {
				return a.FeeCountPending
			}
			if c.Replayed != nil {
				*c.Replayed = true
			}
			return nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return feeStorageError("replay", e)
		}
	}
	return f.apply(ctx, target, result, digest[:])
}
func (f *feeTx) apply(ctx context.Context, target string, result *json.RawMessage, digest []byte) error {
	c, tx := f.c, f.tx
	out, e := f.dispatch(ctx)
	if errors.Is(e, pgx.ErrNoRows) {
		return a.FeeNotFound
	}
	if e != nil {
		return e
	}
	*result, e = json.Marshal(out)
	if e != nil {
		return feeStorageError("apply", e)
	}
	if c.Read {
		return nil
	}
	if c.Key != "" {
		if _, e = tx.Exec(ctx, "INSERT INTO fee_command(id,subject,command_key,fingerprint,operation,response) VALUES ($1,$2,$3,$4,$5,$6)", value.NewID(), c.Subject, c.Key, digest, c.Operation, *result); e != nil {
			return feeStorageError("apply", e)
		}
	}
	entry := audit.Entry{Action: c.Permission, TargetType: target, TargetID: f.c.Target}
	// These actions record the changed field only (0009 FR-005).
	switch result := out.(type) {
	case a.FeeStatementResult:
		if result.Added > 0 {
			entry.Changes = []audit.Change{{Field: "lines", Secret: true}}
		}
	case a.CollectionRefund:
		if c.Operation == "decideCollectionRefund" {
			entry.Changes = []audit.Change{{Field: "status", Secret: true}}
		}
	}
	if e = f.Audit.Record(ctx, tx, entry); e != nil {
		return a.FeeError("audit-unavailable")
	}
	return nil
}
func (f *feeTx) dispatch(ctx context.Context) (any, error) {
	switch f.c.Operation {
	case "listCollectionRefunds", "createCollectionRefund", "decideCollectionRefund", "listGatewayPayments", "listGatewaySettlements", "listGatewayReconciliations", "retryGatewayReconciliation":
		return f.gateway(ctx)
	case "importFeeStatement":
		return f.importStatement(ctx, f.c.Input.(a.FeeStatementImport))
	case "listFeeStatementLines":
		return f.statementLines(ctx, f.c.Input.(a.FeeStatementQuery))
	case "confirmFeeStatementLine":
		return f.confirmStatement(ctx, f.c.Input.(a.FeeStatementConfirmation))
	case "listGuardianFeeInvoices", "listGuardianFeeReceipts", "getGuardianFeeReceipt":
		return f.guardian(ctx)
	case "getFeeAging", "getFeeMonthlySummary":
		return f.reports(ctx)
	case "listFeeCorrections", "proposeFeeCorrection", "decideFeeCorrection":
		return f.corrections(ctx)
	case "getFeeReceipt", "listFeeReceipts", "listFeePayments":
		return f.collections(ctx)
	case "recordFeeContribution":
		return f.contribution(ctx, f.c.Input.(a.FeeContributionCreate))
	case "recordFeePayment", "recordFeePaymentSession":
		return f.collect(ctx)
	case "listFeeCash", "listFeeHandovers", "submitFeeHandover", "countFeeHandover", "resolveFeeHandover", "listFeeDeposits", "recordFeeDeposit":
		return f.cash(ctx)
	case "getFeeInvoice", "listFeeInvoices":
		return f.invoices(ctx)
	}
	return f.dispatchBilling(ctx)
}
func (f *feeTx) dispatchBilling(ctx context.Context) (any, error) {
	switch f.c.Operation {
	case "previewFeeBillRun":
		return f.preview(ctx, f.c.Input.(a.FeeBillSelection))
	case "issueFeeBillRun":
		return f.issue(ctx, f.c.Input.(a.FeeBillIssue))
	case "resumeFeeBillRun":
		return f.resume(ctx, f.c.Input.(a.FeeBillRunResume))
	case "issueEarlyFeeInvoices":
		return f.early(ctx, f.c.Input.(a.FeeEarlyIssueCreate))
	case "getFeeBillRun":
		var r a.FeeBillRun
		f.targets = []value.ID{f.c.Target}
		e := f.tx.QueryRow(ctx, "SELECT result FROM fee_bill_run WHERE id=$1", f.c.Target).Scan(&r)
		return r, feeStorageError("dispatch billing", e)
	case "listFeePlans", "listFeeReliefs":
		return f.listPlans(ctx)
	case "createFeePlan", "updateFeePlan", "publishFeePlan", "archiveFeePlan":
		return f.plan(ctx)
	case "previewOpeningArrears", "proposeOpeningArrears", "listOpeningArrearBatches", "decideOpeningArrears":
		return f.opening(ctx)
	case "proposeFeeRelief", "decideFeeRelief", "proposeFeeReliefRevocation", "decideFeeReliefRevocation":
		return f.relief(ctx)
	}
	return nil, a.FeeUnauthorised
}
func (f *feeTx) rule(ctx context.Context, kind string, on value.Date, custody, opening bool) (org.FeeAuthority, error) {
	if f.Basis == nil {
		return org.FeeAuthority{}, a.FeeUnauthorised
	}
	rule, e := f.Basis.FeeAuthority(ctx, f.tx, f.today)
	if e != nil {
		return rule, e
	}
	if e = a.CheckFeeRule(rule, f.today, kind, custody, opening); e != nil {
		return rule, e
	}
	return rule, a.CheckFeeRule(rule, on, kind, custody, opening)
}

func feeStorageError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("fees %s: %w", operation, err)
}

func (f *feeTx) gateway(ctx context.Context) (any, error) {
	switch f.c.Operation {
	case "listGatewayReconciliations":
		return f.gatewayChecks(ctx, f.c.Input.(a.GatewayReconciliationQuery))
	case "listGatewaySettlements":
		return f.settlements(ctx, f.c.Input.(a.GatewayHistoryQuery))
	case "retryGatewayReconciliation":
		return f.retryReport(ctx, f.c.Input.(a.GatewayReportRequest))
	case "listCollectionRefunds":
		return f.refunds(ctx, f.c.Input.(a.CollectionRefundQuery))
	case "createCollectionRefund":
		return f.requestRefund(ctx, f.c.Input.(a.CollectionRefundCreate))
	case "decideCollectionRefund":
		return f.decideRefund(ctx, f.c.Input.(a.FeeDecision))
	case "listGatewayPayments":
		return f.gatewayPayments(ctx, f.c.Input.(a.GatewayQuery))
	}
	return nil, a.FeeInvalid
}
