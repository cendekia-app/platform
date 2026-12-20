package http

import (
	"context"
	"errors"
	nethttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// LedgerReconciliation is the unit's latest nightly ledger reconciliation summary.
type LedgerReconciliation struct {
	Status          string     `json:"status" enum:"ok,difference,failed,never_run" doc:"Outcome of the unit's latest nightly reconciliation; never_run when none exists." example:"ok"`
	RunID           *value.ID  `json:"runId,omitempty" format:"uuid" maxLength:"36" nullable:"false" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a72"`
	StartedAt       *time.Time `json:"startedAt,omitempty" format:"date-time" nullable:"false" example:"2027-01-09T01:00:00Z"`
	FinishedAt      *time.Time `json:"finishedAt,omitempty" format:"date-time" nullable:"false" example:"2027-01-09T01:04:00Z"`
	JournalsChecked *int32     `json:"journalsChecked,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false" example:"120"`
	AccountsChecked *int32     `json:"accountsChecked,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false" example:"85"`
	PostingsChecked *int32     `json:"postingsChecked,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false" example:"240"`
	DifferenceCount *int32     `json:"differenceCount,omitempty" format:"int32" minimum:"0" maximum:"2147483647" nullable:"false" example:"0"`
}

// SchemaDescription describes LedgerReconciliation in the OpenAPI document.
func (LedgerReconciliation) SchemaDescription() string {
	return "Outcome and counts of the unit's latest nightly ledger reconciliation."
}

// ReconciliationDifference describes one invariant violation found by reconciliation.
type ReconciliationDifference struct {
	AmountOutOfRange bool      `json:"amountOutOfRange" doc:"Both amounts are null when either amount or their difference exceeds the exact range." example:"false"`
	Check            string    `json:"check" enum:"journal_unbalanced,journal_too_few_postings,balance_mismatch,negative_balance,balance_chain_broken,reversal_mismatch" example:"balance_mismatch"`
	JournalID        *value.ID `json:"journalId,omitempty" format:"uuid" maxLength:"36" nullable:"false" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a73"`
	AccountID        *value.ID `json:"accountId,omitempty" format:"uuid" maxLength:"36" nullable:"false" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	PostingID        *value.ID `json:"postingId,omitempty" format:"uuid" maxLength:"36" nullable:"false" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a74"`
	Expected         *int64    `json:"expected" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" nullable:"true" doc:"Signed rupiah the check expected (a sum, a balance or zero)." example:"10000"`
	Actual           *int64    `json:"actual" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" nullable:"true" doc:"Signed rupiah the check found." example:"11000"`
}

// SchemaDescription describes ReconciliationDifference in the OpenAPI document.
func (ReconciliationDifference) SchemaDescription() string {
	return "One ledger difference reported by a reconciliation check."
}

// ReconciliationRun is one unit's record from a nightly reconciliation run.
type ReconciliationRun struct {
	ID              value.ID                   `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a75"`
	UnitID          value.ID                   `json:"unitId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	StartedAt       time.Time                  `json:"startedAt" format:"date-time" example:"2027-01-09T01:00:00Z"`
	FinishedAt      *time.Time                 `json:"finishedAt,omitempty" format:"date-time" nullable:"false" example:"2027-01-09T01:04:00Z"`
	Status          string                     `json:"status" enum:"ok,difference,failed" example:"ok"`
	JournalsChecked int32                      `json:"journalsChecked" format:"int32" minimum:"0" maximum:"2147483647" example:"120"`
	AccountsChecked int32                      `json:"accountsChecked" format:"int32" minimum:"0" maximum:"2147483647" example:"85"`
	PostingsChecked int32                      `json:"postingsChecked" format:"int32" minimum:"0" maximum:"2147483647" example:"240"`
	DifferenceCount int32                      `json:"differenceCount" format:"int32" minimum:"0" maximum:"2147483647" doc:"All differences found; only the first 100 are listed in differences." example:"0"`
	FailureReason   *string                    `json:"failureReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"Error class when status is failed (for example \"timeout\"); never personal data."`
	Differences     []ReconciliationDifference `json:"differences" maxItems:"100"`
}

// SchemaDescription describes ReconciliationRun in the OpenAPI document.
func (ReconciliationRun) SchemaDescription() string {
	return "One unit's nightly reconciliation run, its counts and up to 100 differences."
}

// ReconciliationRunList is a cursor-paginated page of reconciliation runs.
type ReconciliationRunList struct {
	Items      []ReconciliationRun `json:"items" maxItems:"200"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription describes ReconciliationRunList in the OpenAPI document.
func (ReconciliationRunList) SchemaDescription() string {
	return "Reconciliation runs ordered by startedAt descending, then ID descending."
}

type listReconciliationRunsInput struct {
	UnitID string `query:"unitId" format:"uuid" maxLength:"36" doc:"Filter runs by unit ID."`
	Status string `query:"status" enum:"ok,difference,failed" doc:"Filter runs by outcome status."`
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

func (h *Savings) registerReconciliationContracts(c app.Contracts) {
	app.Handle(c, "unit", "finance.reconciliation.read", huma.Operation{
		OperationID: "getLedgerReconciliation",
		Method:      nethttp.MethodGet,
		Path:        "/ledger/reconciliation",
		Summary:     "Status rekonsiliasi buku besar unit",
		Description: "Returns the unit's latest nightly ledger reconciliation status, counts and timestamp, or never_run when none exists.",
	}, h.latestReconciliation)
	app.Handle(c, "console", "finance.reconciliation_run.read", huma.Operation{
		OperationID: "listReconciliationRuns",
		Method:      nethttp.MethodGet,
		Path:        "/console/ledger/reconciliation-runs",
		Summary:     "Daftar pemeriksaan rekonsiliasi buku besar",
		Description: "Lists nightly ledger reconciliation runs across all units newest first, optionally filtered by unit and status. Problems: invalid-cursor.",
	}, h.reconciliationRuns)
}

// ReconciliationStore separates a unit summary from the audited console page.
type ReconciliationStore interface {
	LatestReconciliation(context.Context) (domain.Reconciliation, error)
	ReconciliationRuns(context.Context, string, string, int32, string) ([]domain.Reconciliation, *string, error)
}

func unsafeAmount(err error) bool {
	var pg *pgconn.PgError
	return errors.Is(err, ledger.ErrAmountOutOfRange) || errors.As(err, &pg) && pg.Code == "22003"
}

func (h *Savings) latestReconciliation(ctx context.Context, _ *struct{}) (*result[LedgerReconciliation], error) {
	if h.Reconciliations == nil {
		return nil, unavailable()
	}
	v, err := h.Reconciliations.LatestReconciliation(ctx)
	if err != nil {
		return nil, depositProblem(err)
	}
	out := LedgerReconciliation{Status: v.Status}
	if v.Status != "never_run" {
		out.RunID, out.StartedAt, out.FinishedAt = &v.RunID, &v.StartedAt, v.FinishedAt
		out.AccountsChecked, out.JournalsChecked, out.PostingsChecked, out.DifferenceCount = &v.Accounts, &v.Journals, &v.Postings, &v.Count
	}
	return &result[LedgerReconciliation]{Body: out}, nil
}

func (h *Savings) reconciliationRuns(ctx context.Context, in *listReconciliationRunsInput) (*result[ReconciliationRunList], error) {
	if h.Reconciliations == nil {
		return nil, unavailable()
	}
	rows, next, err := h.Reconciliations.ReconciliationRuns(tenancy.WithConsole(ctx), in.UnitID, in.Status, in.Limit, in.Cursor)
	if errors.Is(err, domain.ErrUnavailable) {
		return nil, cashError(503, "unavailable", "Riwayat pemeriksaan belum tersedia")
	}
	if errors.Is(err, domain.ErrCursor) {
		return nil, cashError(400, "invalid-cursor", "Muat ulang riwayat pemeriksaan")
	}
	if err != nil {
		return nil, depositProblem(err)
	}
	list := ReconciliationRunList{Items: make([]ReconciliationRun, 0, len(rows)), NextCursor: next}
	for _, v := range rows {
		item := ReconciliationRun{ID: v.ID, UnitID: v.UnitID, StartedAt: v.StartedAt, FinishedAt: v.FinishedAt, Status: v.Status, JournalsChecked: v.Journals, AccountsChecked: v.Accounts, PostingsChecked: v.Postings, DifferenceCount: v.Count, FailureReason: v.Failure, Differences: make([]ReconciliationDifference, 0, len(v.Differences))}
		for _, d := range v.Differences {
			diff := ReconciliationDifference{Check: d.Check, JournalID: d.Journal, AccountID: d.Account, PostingID: d.Posting, AmountOutOfRange: d.AmountOutOfRange}
			if !d.AmountOutOfRange {
				expected, actual := int64(d.Expected), int64(d.Actual)
				diff.Expected, diff.Actual = &expected, &actual
			}
			item.Differences = append(item.Differences, diff)
		}
		list.Items = append(list.Items, item)
	}
	return &result[ReconciliationRunList]{Body: list}, nil
}
