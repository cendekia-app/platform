package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type staffRoles struct {
	access.Service
	staff value.ID
}

func (r staffRoles) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (staffRoles) CurrentRoles(context.Context) ([]string, error)   { return nil, nil }
func (staffRoles) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, nil
}

type deskNames struct{ student, staff value.ID }

func (n deskNames) StudentsByIDs(context.Context, []people.StudentID) ([]people.StudentInfo, error) {
	return []people.StudentInfo{{ID: n.student, FullName: "Siswa Contoh"}}, nil
}

func (n deskNames) Staff(_ context.Context, id people.StaffID, _ value.Date) (people.StaffInfo, error) {
	if id != n.staff {
		return people.StaffInfo{}, people.ErrNotFound
	}
	return people.StaffInfo{ID: id, FullName: "Petugas Contoh"}, nil
}

func withdrawalRows(ctx context.Context, h *Savings, rows []application.Deduction) []Withdrawal {
	out := make([]Withdrawal, len(rows))
	for i, f := range h.debitFacts(ctx, rows) {
		out[i] = withdrawalBody(rows[i], f)
	}
	return out
}

func TestWithdrawalsNameStudentAndRequester(t *testing.T) {
	me, other, student := value.NewID(), value.NewID(), value.NewID()
	h := &Savings{Names: deskNames{student: student, staff: me}}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Write: true})
	rows := []application.Deduction{
		{StudentID: student, RequestedBy: me, RequestedAt: time.Unix(0, 0), ReceiptNumber: "TRK-1"},
		{StudentID: student, RequestedBy: other, RequestedAt: time.Unix(0, 0)},
	}
	h.Requests.Roles = staffRoles{staff: me}
	got := withdrawalRows(ctx, h, rows)
	mine, theirs := got[0], got[1]
	if mine.RequestedByYou == nil || !*mine.RequestedByYou || theirs.RequestedByYou == nil || *theirs.RequestedByYou {
		t.Fatalf("requestedByYou = %v, %v", mine.RequestedByYou, theirs.RequestedByYou)
	}
	if mine.StudentName == nil || *mine.StudentName != "Siswa Contoh" || mine.RequestedByName == nil || *mine.RequestedByName != "Petugas Contoh" {
		t.Fatalf("names = %+v", mine)
	}
	if theirs.RequestedByName != nil {
		t.Fatal("an unknown requester must stay unnamed")
	}
	if mine.ReceiptNumber == nil || *mine.ReceiptNumber != "TRK-1" || theirs.ReceiptNumber != nil {
		t.Fatalf("receipt numbers = %v, %v", mine.ReceiptNumber, theirs.ReceiptNumber)
	}
}

// brokenRoles knows who is signed in but cannot read roles.
type brokenRoles struct{ staffRoles }

func (brokenRoles) CurrentRoles(context.Context) ([]string, error) {
	return nil, errors.New("directory down")
}
func (brokenRoles) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, errors.New("directory down")
}

type unknownCaller struct{ staffRoles }

func (unknownCaller) CurrentStaff(context.Context) (value.ID, error) {
	return value.ID{}, errors.New("directory down")
}

type brokenNames struct{}

func (brokenNames) StudentsByIDs(context.Context, []people.StudentID) ([]people.StudentInfo, error) {
	return nil, errors.New("directory down")
}

func (brokenNames) Staff(context.Context, people.StaffID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{}, errors.New("directory down")
}

// A withdrawal that is already recorded stays readable when the optional facts cannot be looked up.
func TestWithdrawalsSurviveFailedLookups(t *testing.T) {
	me := value.NewID()
	rows := []application.Deduction{{ID: value.NewID(), StudentID: value.NewID(), RequestedBy: me, RequestedAt: time.Unix(0, 0)}}

	h := &Savings{Names: brokenNames{}}
	h.Requests.Roles = brokenRoles{staffRoles{staff: me}}
	got := withdrawalRows(t.Context(), h, rows)
	if got[0].ID != rows[0].ID || got[0].StudentName != nil || got[0].RequestedByName != nil {
		t.Fatalf("row = %+v", got[0])
	}
	if got[0].RequestedByYou == nil || !*got[0].RequestedByYou {
		t.Fatal("the requester must be recognised without the role lists")
	}

	h.Requests.Roles = unknownCaller{}
	got = withdrawalRows(t.Context(), h, rows)
	if got[0].RequestedByYou != nil {
		t.Fatal("an unknown caller must not read as not the requester")
	}
}

type readLog struct {
	audit.Service
	reads []audit.Read
	err   error
}

func (l *readLog) RecordRead(_ context.Context, r audit.Read) error {
	l.reads = append(l.reads, r)
	return l.err
}

type deskAccess struct {
	access.Service
	staff value.ID
}

func (r deskAccess) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (deskAccess) CurrentRoles(context.Context) ([]string, error)   { return nil, nil }
func (deskAccess) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, nil
}
func (deskAccess) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return access.Filter{All: true}, nil
}

type fakeWithdrawalStore struct {
	application.RequestStore
	row    application.Deduction
	replay bool
}

func (s fakeWithdrawalStore) Deductions(context.Context, application.RequestQuery) ([]application.Deduction, error) {
	return []application.Deduction{s.row}, nil
}
func (s fakeWithdrawalStore) Withdraw(context.Context, domain.CashActor, application.WithdrawCommand) (application.Deduction, bool, error) {
	return s.row, s.replay, nil
}
func (s fakeWithdrawalStore) CancelDebit(context.Context, domain.CashActor, application.Decision) (application.Deduction, error) {
	return s.row, nil
}
func (s fakeWithdrawalStore) DecideDebit(context.Context, domain.CashActor, application.DeskCommand, string) (application.Deduction, bool, error) {
	return s.row, s.replay, nil
}

// Names leave the server only after the read is on record (audit FR-010, FR-011).
func TestWithdrawalReadsAreRecorded(t *testing.T) {
	me, student := value.NewID(), value.NewID()
	row := application.Deduction{
		ID: value.NewID(), AccountID: value.NewID(), StudentID: student, PaidFromAccountID: value.NewID(),
		Amount: 10000, Status: "pending_approval", RequestedBy: me, RequestedAt: time.Unix(0, 0),
		ExpiresAt: time.Unix(3600, 0), Version: 1, ReceiptNumber: "KW/2026/000001",
	}
	log := &readLog{}
	h := &Savings{Names: deskNames{student: student, staff: me}}
	h.Requests = application.Requests{
		Store: fakeWithdrawalStore{row: row},
		Roles: deskAccess{staff: me},
		Clock: value.FixedClock{T: time.Unix(0, 0)},
	}
	h.Receipts.Audit = log

	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Write: true}
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "staff"), scope)))
	})
	h.registerWithdrawalContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})

	// Read endpoints record sensitive reads and return names when audit succeeds.
	for _, tc := range []struct{ path, op string }{
		{"/savings/withdrawals", "listWithdrawals"},
		{"/savings/withdrawals/" + row.ID.String(), "getWithdrawal"},
	} {
		log.reads = nil
		res := api.Get(tc.path)
		if res.Code != http.StatusOK {
			t.Fatalf("%s: status %d body %s", tc.op, res.Code, res.Body.String())
		}
		if !strings.Contains(res.Body.String(), "Siswa Contoh") {
			t.Fatalf("%s: expected student name in %s", tc.op, res.Body.String())
		}
		if len(log.reads) != 1 || log.reads[0].Operation != tc.op || log.reads[0].TargetCount != 1 || log.reads[0].TargetIDs[0] != row.ID {
			t.Fatalf("%s: reads = %+v", tc.op, log.reads)
		}
	}

	// FR-011: read endpoints return 503 audit-unavailable and NO data when read auditing fails.
	log.err = errors.New("audit down")
	for _, path := range []string{"/savings/withdrawals", "/savings/withdrawals/" + row.ID.String()} {
		res := api.Get(path)
		if res.Code != http.StatusServiceUnavailable || !strings.Contains(res.Body.String(), "audit-unavailable") {
			t.Fatalf("audit failure on %s: status %d body %s", path, res.Code, res.Body.String())
		}
		if strings.Contains(res.Body.String(), row.ID.String()) || strings.Contains(res.Body.String(), "Siswa Contoh") {
			t.Fatalf("audit failure on %s leaked data: %s", path, res.Body.String())
		}
	}
}

// Withdrawal writes record a sensitive read before returning names, including replays; if auditing fails after the
// write committed, the committed money result still reaches the desk without the names.
func TestWithdrawalWritesAuditNamesAndKeepMoneyResult(t *testing.T) {
	me, student, guardian := value.NewID(), value.NewID(), value.NewID()
	row := application.Deduction{
		ID: value.NewID(), AccountID: value.NewID(), StudentID: student, PaidFromAccountID: value.NewID(),
		Amount: 25000, Status: "approved", RequestedBy: me, RequestedAt: time.Unix(0, 0),
		ExpiresAt: time.Unix(3600, 0), Version: 2, ReceiptNumber: "KW/2026/000042",
	}
	store := &fakeWithdrawalStore{row: row}
	log := &readLog{}
	h := &Savings{Names: deskNames{student: student, staff: me}}
	h.Requests = application.Requests{
		Store: store,
		Roles: deskAccess{staff: me},
		Clock: value.FixedClock{T: time.Unix(0, 0)},
	}
	h.Receipts.Audit = log

	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Write: true}
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "staff"), scope)))
	})
	h.registerWithdrawalContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})

	cases := []struct {
		op      string
		path    string
		body    string
		wantOK  int
		headers []string
	}{
		{"createWithdrawal", "/savings/withdrawals", `{"accountId":"` + row.AccountID.String() + `","amount":25000,"paidFromAccountId":"` + row.PaidFromAccountID.String() + `"}`, http.StatusCreated, []string{"Idempotency-Key: k1"}},
		{"cancelWithdrawal", "/savings/withdrawals/" + row.ID.String() + "/cancel", `{"reason":"Salah nominal di loket"}`, http.StatusOK, []string{`If-Match: "1"`}},
		{"approveWithdrawal", "/savings/withdrawals/" + row.ID.String() + "/approve", `{"channel":"teller_pin","guardianId":"` + guardian.String() + `","pin":"123456"}`, http.StatusOK, []string{"Idempotency-Key: k2", `If-Match: "1"`}},
		{"declineWithdrawal", "/savings/withdrawals/" + row.ID.String() + "/decline", `{"channel":"teller_pin","guardianId":"` + guardian.String() + `","pin":"123456"}`, http.StatusOK, []string{"Idempotency-Key: k3", `If-Match: "1"`}},
	}

	// Normal writes and idempotent replays must record a read before returning names.
	for _, replay := range []bool{false, true} {
		store.replay = replay
		log.err = nil
		for _, tc := range cases {
			log.reads = nil
			args := append([]any{"Content-Type: application/json"}, toAny(tc.headers)...)
			args = append(args, strings.NewReader(tc.body))
			res := api.Post(tc.path, args...)
			if res.Code != tc.wantOK {
				t.Fatalf("%s replay=%v: status %d body %s", tc.op, replay, res.Code, res.Body.String())
			}
			var got Withdrawal
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatalf("%s decode: %v", tc.op, err)
			}
			if got.StudentName == nil || *got.StudentName != "Siswa Contoh" || got.RequestedByName == nil {
				t.Fatalf("%s replay=%v: expected names, got %+v", tc.op, replay, got)
			}
			if len(log.reads) != 1 || log.reads[0].Operation != tc.op || log.reads[0].TargetIDs[0] != row.ID {
				t.Fatalf("%s replay=%v: reads = %+v", tc.op, replay, log.reads)
			}
		}
	}

	// If read auditing fails after the write committed, return the money result WITHOUT names.
	log.err = errors.New("audit down")
	for _, tc := range cases {
		args := append([]any{"Content-Type: application/json"}, toAny(tc.headers)...)
		args = append(args, strings.NewReader(tc.body))
		res := api.Post(tc.path, args...)
		if res.Code != tc.wantOK {
			t.Fatalf("%s audit down: status %d body %s", tc.op, res.Code, res.Body.String())
		}
		var got Withdrawal
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s audit down decode: %v", tc.op, err)
		}
		if got.ID != row.ID || got.Amount != row.Amount || got.ReceiptNumber == nil || *got.ReceiptNumber != row.ReceiptNumber {
			t.Fatalf("%s audit down: money result lost: %+v", tc.op, got)
		}
		if got.StudentName != nil || got.RequestedByName != nil {
			t.Fatalf("%s audit down: names leaked: %+v", tc.op, got)
		}
	}
}

func toAny(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// balanceAccess lets everyone read purposes, and only some callers the payments made from them.
type balanceAccess struct {
	deskAccess
	payments bool
}

func (r balanceAccess) Filter(_ context.Context, permission string, _ value.Date) (access.Filter, error) {
	if permission == "finance.purpose_payment.read" && !r.payments {
		return access.Filter{}, access.ErrForbidden
	}
	return access.Filter{All: true}, nil
}

type fakePurposeStore struct {
	application.RequestStore
	purpose application.DeductionPurpose
}

func (s fakePurposeStore) Purposes(context.Context, application.RequestQuery) ([]application.DeductionPurpose, error) {
	return []application.DeductionPurpose{s.purpose}, nil
}

// The money held for a purpose is for the treasurer, the principal and the board (spec 0013, DeductionPurpose).
func TestPurposeBalanceStaysWithPaymentReaders(t *testing.T) {
	me := value.NewID()
	held := value.Rupiah(750000)
	for _, payments := range []bool{true, false} {
		h := &Savings{Names: deskNames{staff: me}}
		h.Requests = application.Requests{
			Store: fakePurposeStore{purpose: application.DeductionPurpose{ID: value.NewID(), Name: "Buku LKS", Status: "active", PayableBalance: &held, UseCount: 3, ProposedBy: me, Version: 1}},
			Roles: balanceAccess{deskAccess: deskAccess{staff: me}, payments: payments},
			Clock: value.FixedClock{T: time.Unix(0, 0)},
		}
		page, err := h.listDeductionPurposes(t.Context(), &listDeductionPurposesInput{Limit: 200})
		if err != nil {
			t.Fatal(err)
		}
		got := page.Body.Items[0]
		if (got.PayableBalance != nil) != payments {
			t.Fatalf("payments=%v: payable balance = %v", payments, got.PayableBalance)
		}
		if got.UseCount != 3 || got.ProposedByYou == nil || !*got.ProposedByYou || got.ProposedByName == nil {
			t.Fatalf("purpose facts = %+v", got)
		}
	}
}

// Deductions follow the withdrawal rule: names leave the server only after the read is on record.
func TestDeductionReadsAreRecorded(t *testing.T) {
	me, student := value.NewID(), value.NewID()
	row := application.Deduction{ID: value.NewID(), StudentID: student, Status: "approved", RequestedBy: me, ReceiptNumber: "KW/2026/000003"}
	log := &readLog{}
	h := &Savings{Names: deskNames{student: student, staff: me}}
	h.Requests = application.Requests{Store: fakeWithdrawalStore{row: row}, Roles: deskAccess{staff: me}, Clock: value.FixedClock{T: time.Unix(0, 0)}}
	h.Receipts.Audit = log
	page, err := h.listDeductions(t.Context(), &listDeductionsInput{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	got := page.Body.Items[0]
	if got.StudentName == nil || got.RequestedByName == nil || got.ReceiptNumber == nil || len(log.reads) != 1 || log.reads[0].Operation != "listDeductions" || log.reads[0].TargetType != "finance.deduction" {
		t.Fatalf("row = %+v, reads = %+v", got, log.reads)
	}
	log.err = errors.New("audit down")
	if _, err := h.listDeductions(t.Context(), &listDeductionsInput{Limit: 50}); err == nil {
		t.Fatal("an unrecorded read returned data")
	}
	written := h.writtenDeduction(t.Context(), "cancelDeduction", row)
	if written.StudentName != nil || written.RequestedByName != nil || written.RequestedByYou == nil {
		t.Fatalf("unrecorded write = %+v", written)
	}
}
