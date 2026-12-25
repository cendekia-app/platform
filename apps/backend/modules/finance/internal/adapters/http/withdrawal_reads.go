package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// NameDirectory resolves the names a desk shows in place of internal IDs.
type NameDirectory interface {
	StudentsByIDs(ctx context.Context, ids []people.StudentID) ([]people.StudentInfo, error)
	Staff(ctx context.Context, id people.StaffID, on value.Date) (people.StaffInfo, error)
}

// withdrawals renders rows with the student's and requester's names and whether the caller recorded them. These are
// optional: a row may describe a write that already committed, so a failed lookup is logged and its field omitted.
func (h *Savings) withdrawals(ctx context.Context, rows []application.Deduction) []Withdrawal {
	out := make([]Withdrawal, len(rows))
	for i, d := range rows {
		out[i] = withdrawalBody(d)
	}
	if len(rows) == 0 {
		return out
	}
	h.markRequester(ctx, rows, out)
	if h.Names == nil {
		return out
	}
	if err := h.nameStudents(ctx, rows, out); err != nil {
		lookupFailed(ctx, err)
	}
	if err := h.nameRequesters(ctx, rows, out); err != nil {
		lookupFailed(ctx, err)
	}
	return out
}

// viewedWithdrawals is withdrawals for a read. Per spec 0009 FR-010/FR-011, the read entry is recorded before any row
// leaves the server; if auditing fails, no data is returned and the caller gets 503 audit-unavailable.
func (h *Savings) viewedWithdrawals(ctx context.Context, op string, rows []application.Deduction) ([]Withdrawal, error) {
	if h.Receipts.Audit == nil {
		return nil, domain.ErrAuditUnavailable
	}
	if len(rows) == 0 {
		return []Withdrawal{}, nil
	}
	ids := make([]value.ID, len(rows))
	var count int32
	for i, d := range rows {
		ids[i] = d.ID
		count++
	}
	if err := h.Receipts.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "finance.withdrawal", TargetIDs: ids, TargetCount: count}); err != nil {
		return nil, fmt.Errorf("record withdrawal read: %w", domain.ErrAuditUnavailable)
	}
	return h.withdrawals(ctx, rows), nil
}

// writtenWithdrawal renders a committed withdrawal write (including replays). Names are attached only after a
// sensitive read is recorded (spec 0009 FR-010/BR-002); if auditing fails after the write committed, the money result
// still reaches the desk without the names.
func (h *Savings) writtenWithdrawal(ctx context.Context, op string, d application.Deduction) Withdrawal {
	rows := []application.Deduction{d}
	out := []Withdrawal{withdrawalBody(d)}
	out[0].StudentName = nil
	h.markRequester(ctx, rows, out)
	err := domain.ErrAuditUnavailable
	if h.Receipts.Audit != nil {
		err = h.Receipts.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "finance.withdrawal", TargetIDs: []value.ID{d.ID}, TargetCount: 1})
	}
	if err != nil {
		lookupFailed(ctx, err)
		return out[0]
	}
	if h.Names == nil {
		return out[0]
	}
	if err := h.nameStudents(ctx, rows, out); err != nil {
		lookupFailed(ctx, err)
	}
	if err := h.nameRequesters(ctx, rows, out); err != nil {
		lookupFailed(ctx, err)
	}
	return out[0]
}

// markRequester leaves RequestedByYou absent when the caller cannot be identified.
func (h *Savings) markRequester(ctx context.Context, rows []application.Deduction, out []Withdrawal) {
	staff, err := h.Requests.Roles.CurrentStaff(ctx)
	// Forbidden means the caller has no staff record, so they recorded nothing.
	if err != nil && !errors.Is(err, authz.ErrForbidden) {
		lookupFailed(ctx, err)
		return
	}
	for i, d := range rows {
		mine := staff != (value.ID{}) && d.RequestedBy == staff
		out[i].RequestedByYou = &mine
	}
}

// lookupFailed records the error type only, since a directory error can carry personal data.
func lookupFailed(ctx context.Context, err error) {
	slog.WarnContext(ctx, "withdrawal detail lookup failed", "error_type", fmt.Sprintf("%T", err))
}

func (h *Savings) nameStudents(ctx context.Context, rows []application.Deduction, out []Withdrawal) error {
	ids := make([]people.StudentID, len(rows))
	for i, d := range rows {
		ids[i] = d.StudentID
	}
	students, err := h.Names.StudentsByIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("name withdrawal students: %w", err)
	}
	names := make(map[value.ID]string, len(students))
	for _, s := range students {
		names[s.ID] = s.FullName
	}
	for i, d := range rows {
		if name, ok := names[d.StudentID]; ok {
			out[i].StudentName = &name
		}
	}
	return nil
}

// nameRequesters leaves a requester unnamed when the staff record is gone.
func (h *Savings) nameRequesters(ctx context.Context, rows []application.Deduction, out []Withdrawal) error {
	staff := map[value.ID]string{}
	for i, d := range rows {
		name, seen := staff[d.RequestedBy]
		if !seen {
			info, err := h.Names.Staff(ctx, d.RequestedBy, value.DayOf(d.RequestedAt))
			if err != nil && !errors.Is(err, people.ErrNotFound) {
				return fmt.Errorf("name withdrawal requester: %w", err)
			}
			name = info.FullName
			staff[d.RequestedBy] = name
		}
		if name != "" {
			out[i].RequestedByName = &name
		}
	}
	return nil
}
