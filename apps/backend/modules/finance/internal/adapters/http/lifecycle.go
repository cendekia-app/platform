package http

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func accountProblem(err error) error {
	if unsafeAmount(err) {
		return depositProblem(err)
	}
	if errors.Is(err, domain.ErrNotCleared) {
		return cashProblem(err)
	}
	for _, p := range []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrAccountNotFound, 404, "not-found"},
		{domain.ErrAccountForbidden, 403, "forbidden"},
		{domain.ErrStudentNotRegistered, 422, "student-not-registered"},
		{domain.ErrAccountExists, 409, "account-exists"},
		{domain.ErrIdempotencyKeyReused, 409, "idempotency-key-reused"},
		{domain.ErrInvalidStatus, 409, "invalid-status"},
		{domain.ErrAccountNotEmpty, 409, "account-not-empty"},
		{domain.ErrPendingDeposit, 409, "deposit-pending"},
		{domain.ErrStaleVersion, 412, "version-conflict"},
		{access.ErrNotFound, 404, "not-found"},
		{access.ErrForbidden, 403, "forbidden"},
		// A provider whose story has not landed (roster enrolment, people staff) is a missing feature, not a fault.
		{roster.ErrNotImplemented, 501, "not-implemented"},
		{people.ErrNotImplemented, 501, "not-implemented"},
	} {
		if errors.Is(err, p.err) {
			title := p.err.Error()
			if p.status == 501 {
				title = "Fitur ini belum tersedia"
			}
			return &app.ProblemDetails{Status: p.status, Type: "https://cendekia.app/problems/" + p.code, Title: title}
		}
	}
	return err
}

func unavailable() error {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/not-implemented", Title: "Fitur ini belum tersedia", Status: 501}
}

func (h *Savings) createAccount(ctx context.Context, in *createSavingsAccountInput) (*result[SavingsAccount], error) {
	if h.accounts == nil || h.accounts.People == nil || h.accounts.Roster == nil {
		return nil, unavailable()
	}
	a, err := h.accounts.Create(ctx, in.Body.StudentID, in.IdempotencyKey)
	if err != nil {
		return nil, accountProblem(err)
	}
	return &result[SavingsAccount]{Body: accountBody(a)}, nil
}

func accountBody(a domain.Account) SavingsAccount {
	return SavingsAccount{ID: a.ID, StudentID: a.StudentID, Balance: int64(a.Balance), Status: &a.Status, Version: &a.Version, OpenedOn: &a.OpenedOn, ClosedOn: a.ClosedOn, FrozenReason: a.FrozenReason}
}

func (h *Savings) change(ctx context.Context, id value.ID, match, to, reason string) (*result[SavingsAccountStatus], error) {
	if h.accounts == nil || h.accounts.Roles == nil {
		return nil, unavailable()
	}
	v, err := strconv.ParseInt(strings.Trim(match, "\""), 10, 32)
	if err != nil {
		return nil, accountProblem(domain.ErrStaleVersion)
	}
	a, err := h.accounts.Change(ctx, domain.ChangeStatus{AccountID: id, To: to, Reason: reason, Version: int32(v)})
	if err != nil {
		return nil, accountProblem(err)
	}
	return &result[SavingsAccountStatus]{Body: SavingsAccountStatus{ID: a.ID, Status: a.Status, Version: a.Version, FrozenReason: a.FrozenReason, ClosedOn: a.ClosedOn}}, nil
}
func (h *Savings) freeze(ctx context.Context, in *freezeSavingsAccountInput) (*result[SavingsAccountStatus], error) {
	return h.change(ctx, in.AccountID, in.IfMatch, "frozen", in.Body.Reason)
}
func (h *Savings) unfreeze(ctx context.Context, in *accountVersionInput) (*result[SavingsAccountStatus], error) {
	return h.change(ctx, in.AccountID, in.IfMatch, "active", "")
}
func (h *Savings) closeAccount(ctx context.Context, in *accountVersionInput) (*result[SavingsAccountStatus], error) {
	return h.change(ctx, in.AccountID, in.IfMatch, "closed", "")
}

// WithAccounts attaches the account use cases at startup.
func (h *Savings) WithAccounts(accounts *application.Accounts) *Savings {
	h.accounts = accounts
	return h
}
