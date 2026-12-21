package http

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"math"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func reportProblem(err error) error {
	for _, p := range []struct {
		err         error
		status      int
		code, title string
	}{
		{application.ErrExportLimit, 429, "rate-limited", "Tunggu sampai salah satu ekspor selesai."},
		{application.ErrExportParameters, 422, "export-parameters-invalid", "Periksa pilihan laporan dan tanggal."},
		{application.ErrExportConflict, 409, "idempotency-conflict", "Permintaan ekspor sudah digunakan."},
		{application.ErrNoClosedDay, 409, "no-closed-day", "Belum ada tutup kas yang dikunci."},
		{application.ErrReportPeriod, 422, "period-invalid", "Periksa tanggal awal dan akhir laporan."},
		{application.ErrReportMissing, 404, "not-found", "Laporan tidak ditemukan."},
		{application.ErrReportDenied, 403, "forbidden", "Anda tidak dapat membuka laporan ini."},
		{app.ErrModuleNotActive, 403, "module-not-active", "Tabungan belum aktif."},
		{ledger.ErrInvalidCursor, 422, "invalid-cursor", "Halaman laporan tidak valid."},
		{domain.ErrAuditUnavailable, 503, "audit-unavailable", "Aktivitas belum dapat dicatat."},
	} {
		if errors.Is(err, p.err) {
			return &app.ProblemDetails{Status: p.status, Type: "https://cendekia.app/problems/" + p.code, Title: p.title}
		}
	}
	return app.Problem(503, "Laporan belum dapat ditampilkan.", nil)
}

func reportTotals(a application.ReportAmounts) MovementTotals {
	out := MovementTotals{OpeningBalance: a.Opening, DepositAmount: a.Deposits, DeductionAmount: a.Deductions, WithdrawalAmount: a.Withdrawals, CorrectionNetAmount: a.Corrections, ClosingBalance: a.Closing}
	if a.Payouts != 0 {
		out.PayoutAmount = &a.Payouts
	}
	return out
}

func reportPage[T any](rows []T, p SavingsPageParams, id func(T) value.ID) ([]T, *string, error) {
	if p.Limit < 1 || p.Limit > 200 {
		return nil, nil, ledger.ErrInvalidCursor
	}
	if p.Cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(p.Cursor)
		if err != nil || len(b) != 16 {
			return nil, nil, ledger.ErrInvalidCursor
		}
		i := slices.IndexFunc(rows, func(row T) bool { return id(row) == value.ID(b) })
		if i < 0 {
			return nil, nil, ledger.ErrInvalidCursor
		}
		rows = rows[i+1:]
	}
	if len(rows) <= int(p.Limit) {
		return rows, nil, nil
	}
	rows = rows[:p.Limit]
	key := id(rows[len(rows)-1])
	next := base64.RawURLEncoding.EncodeToString(key[:])
	return rows, &next, nil
}

func (h *Savings) getStudentStatement(ctx context.Context, in *getStudentStatementInput) (*result[StudentStatement], error) {
	a, class, err := h.Reports.Statement(ctx, application.ReportQuery{Operation: "getStudentStatement", Account: in.AccountID, Period: application.ReportPeriod{From: in.From, To: in.To}})
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[StudentStatement]{Body: StudentStatement{Period: Period{From: in.From, To: in.To}, AccountID: a.ID, StudentID: a.Student, StudentName: a.Name, ClassGroupID: class, Totals: reportTotals(a.Totals)}}, nil
}

func (h *Savings) listAccountStatement(ctx context.Context, in *listAccountStatementInput) (*result[StatementLinePage], error) {
	a, _, err := h.Reports.Statement(ctx, application.ReportQuery{Operation: "listAccountStatement", Account: in.AccountID, Period: application.ReportPeriod{From: in.From, To: in.To}})
	if err != nil {
		return nil, reportProblem(err)
	}
	rows, next, err := reportPage(a.Postings, in.SavingsPageParams, func(p application.ReportPosting) value.ID { return p.ID })
	if err != nil {
		return nil, reportProblem(err)
	}
	out := StatementLinePage{Items: make([]StatementLine, 0, len(rows)), NextCursor: next}
	for _, p := range rows {
		line := StatementLine{ID: p.ID, PostingDate: p.On, Kind: p.Kind(), Amount: p.Change, BalanceAfter: p.Balance, RecordedBy: p.Recorder, RecordedAt: p.At}
		if p.Channel != "" {
			line.Channel = &p.Channel
		}
		out.Items = append(out.Items, line)
	}
	return &result[StatementLinePage]{Body: out}, nil
}

func (h *Savings) listClassGroupReport(ctx context.Context, in *listClassGroupReportInput) (*result[ClassGroupReportPage], error) {
	if in.ClassGroupID == (value.ID{}) {
		return nil, reportProblem(application.ErrReportMissing)
	}
	data, err := h.Reports.Summary(ctx, application.ReportQuery{Operation: "listClassGroupReport", Class: in.ClassGroupID, Period: application.ReportPeriod{From: in.From, To: in.To}})
	if err != nil {
		return nil, reportProblem(err)
	}
	slices.SortFunc(data.Accounts, func(a, b application.ReportAccount) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID.String(), b.ID.String()))
	})
	rows, next, err := reportPage(data.Accounts, in.SavingsPageParams, func(a application.ReportAccount) value.ID { return a.ID })
	if err != nil {
		return nil, reportProblem(err)
	}
	out := ClassGroupReportPage{ClassGroupID: in.ClassGroupID, Period: Period{From: in.From, To: in.To}, Totals: reportTotals(data.Totals), Items: make([]StudentReportRow, 0, len(rows)), NextCursor: next}
	for _, a := range rows {
		out.Items = append(out.Items, StudentReportRow{AccountID: a.ID, StudentID: a.Student, StudentName: a.Name, Totals: reportTotals(a.Totals)})
	}
	return &result[ClassGroupReportPage]{Body: out}, nil
}

func (h *Savings) listUnitReport(ctx context.Context, in *listUnitReportInput) (*result[UnitReportPage], error) {
	data, err := h.Reports.Summary(ctx, application.ReportQuery{Operation: "listUnitReport", Period: application.ReportPeriod{From: in.From, To: in.To}})
	if err != nil {
		return nil, reportProblem(err)
	}
	rows := make([]ClassGroupReportRow, 0, len(data.Classes))
	for _, s := range data.Classes {
		row := ClassGroupReportRow{ClassGroupID: s.Class, ClassGroupName: s.Name, AccountCount: data.Counts[s.Class], Totals: reportTotals(data.ByClass[s.Class])}
		if s.Grade != (value.ID{}) {
			row.GradeLevelID = &s.Grade
		}
		rows = append(rows, row)
	}
	items, next, err := reportPage(rows, in.SavingsPageParams, func(row ClassGroupReportRow) value.ID { return row.ClassGroupID })
	if err != nil {
		return nil, reportProblem(err)
	}
	return &result[UnitReportPage]{Body: UnitReportPage{Period: Period{From: in.From, To: in.To}, Totals: reportTotals(data.Totals), AccountCount: int32(min(len(data.Accounts), math.MaxInt32)), Items: items, NextCursor: next}}, nil
}

func (h *Savings) listDormantAccounts(ctx context.Context, in *listDormantAccountsInput) (*result[DormantAccountPage], error) {
	q := application.ReportQuery{Operation: "listDormantAccounts"}
	if in.ClassGroupID != "" {
		id, err := value.ParseID(in.ClassGroupID)
		if err != nil || id == (value.ID{}) {
			return nil, reportProblem(application.ErrReportMissing)
		}
		q.Class = id
	}
	accounts, err := h.Reports.Dormant(ctx, in.InactiveDays, q)
	if err != nil {
		return nil, reportProblem(err)
	}
	rows, next, err := reportPage(accounts, in.SavingsPageParams, func(a application.DormantRow) value.ID { return a.ID })
	if err != nil {
		return nil, reportProblem(err)
	}
	out := DormantAccountPage{Items: make([]DormantAccount, 0, len(rows)), NextCursor: next}
	for _, a := range rows {
		out.Items = append(out.Items, DormantAccount{AccountID: a.ID, StudentID: a.Student, StudentName: a.Name, ClassGroupID: a.Class, Balance: a.Totals.Closing, LastMovementDate: a.Last, InactiveDays: a.Days})
	}
	return &result[DormantAccountPage]{Body: out}, nil
}

func closeState(c application.ReportClose, on value.Date) (string, *value.Rupiah, string) {
	status, role := "locked", "treasurer"
	if c.Date.Before(on) {
		status = "awaiting_close"
	}
	diff := c.Counted - c.Expected
	if diff != 0 {
		role = "principal"
	}
	return status, &diff, role
}

func (h *Savings) getReconciliationSummary(ctx context.Context, in *getReconciliationSummaryInput) (*result[ReconciliationSummary], error) {
	c, err := h.Reports.Reconciliation(ctx, in.Date, application.ReportQuery{Operation: "getReconciliationSummary"})
	if err != nil {
		return nil, reportProblem(err)
	}
	on := in.Date
	if on.IsZero() {
		on = value.Today(h.Reports.Clock)
	}
	out := ReconciliationSummary{AsOfDate: c.Date, StudentSavingsTotal: c.Savings, PurposePayableTotal: c.Payable, SuspenseTotal: c.Suspense, SafeBalance: c.Safe, SafeCountedAmount: c.Counted, StaffCashTotal: c.Cash, StaffReceivableTotal: c.Receivable, DifferenceAmount: c.Difference, BankBalances: make([]BankBalance, 0, len(c.Banks))}
	out.CloseStatus, out.PhysicalDifference, out.ResponsibleRole = closeState(c, on)
	for _, b := range c.Banks {
		out.BankBalances = append(out.BankBalances, BankBalance{CustodyAccountID: b.ID, Label: b.Name, Balance: b.Balance})
	}
	check := NightlyCheck{RanAt: c.Nightly.FinishedAt, DifferenceCount: &c.Nightly.Count}
	switch c.Nightly.Status {
	case "ok":
		check.Status = "passed"
	case "difference":
		check.Status = "differences_found"
	case "failed":
		check.Status = "failed"
		check.DifferenceCount = nil
	default:
		check.Status = "not_run"
		check.DifferenceCount = nil
	}
	out.NightlyCheck = check
	return &result[ReconciliationSummary]{Body: out}, nil
}
