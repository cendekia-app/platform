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

// viewedWithdrawals is withdrawals for a read. Names go out only once the read is on record; without the record the
// rows are still served, so a person can see whether their save went through.
func (h *Savings) viewedWithdrawals(ctx context.Context, op string, rows []application.Deduction) []Withdrawal {
	out := h.withdrawals(ctx, rows)
	if len(out) == 0 {
		return out
	}
	ids := make([]value.ID, len(rows))
	var count int32
	for i, d := range rows {
		ids[i] = d.ID
		count++
	}
	err := domain.ErrUnavailable
	if h.Receipts.Audit != nil {
		err = h.Receipts.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "finance.withdrawal", TargetIDs: ids, TargetCount: count})
	}
	if err != nil {
		lookupFailed(ctx, err)
		for i := range out {
			out[i].StudentName, out[i].RequestedByName = nil, nil
		}
	}
	return out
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

// withdrawal renders one row.
func (h *Savings) withdrawal(ctx context.Context, d application.Deduction) Withdrawal {
	return h.withdrawals(ctx, []application.Deduction{d})[0]
}
