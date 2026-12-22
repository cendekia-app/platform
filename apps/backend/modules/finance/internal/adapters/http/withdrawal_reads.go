package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// NameDirectory resolves the names a desk shows in place of internal IDs.
type NameDirectory interface {
	StudentsByIDs(ctx context.Context, ids []people.StudentID) ([]people.StudentInfo, error)
	Staff(ctx context.Context, id people.StaffID, on value.Date) (people.StaffInfo, error)
}

// withdrawals renders rows with the student's and requester's names and whether the caller recorded them.
func (h *Savings) withdrawals(ctx context.Context, rows []application.Deduction) ([]Withdrawal, error) {
	out := make([]Withdrawal, len(rows))
	for i, d := range rows {
		out[i] = withdrawalBody(d)
	}
	if len(rows) == 0 {
		return out, nil
	}
	if a, err := application.CashCaller(ctx, h.Requests.Roles, false); err == nil && a.Staff != (value.ID{}) {
		for i, d := range rows {
			out[i].RequestedByYou = d.RequestedBy == a.Staff
		}
	}
	if h.Names == nil {
		return out, nil
	}
	ids := make([]people.StudentID, len(rows))
	for i, d := range rows {
		ids[i] = d.StudentID
	}
	students, err := h.Names.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name withdrawal students: %w", err)
	}
	names := make(map[value.ID]string, len(students))
	for _, s := range students {
		names[s.ID] = s.FullName
	}
	staff := map[value.ID]string{}
	for i, d := range rows {
		if name, ok := names[d.StudentID]; ok {
			out[i].StudentName = &name
		}
		name, seen := staff[d.RequestedBy]
		if !seen {
			info, err := h.Names.Staff(ctx, d.RequestedBy, value.DayOf(d.RequestedAt))
			if err != nil && !errors.Is(err, people.ErrNotFound) {
				return nil, fmt.Errorf("name withdrawal requester: %w", err)
			}
			name = info.FullName
			staff[d.RequestedBy] = name
		}
		if name != "" {
			out[i].RequestedByName = &name
		}
	}
	return out, nil
}

// withdrawal renders one row.
func (h *Savings) withdrawal(ctx context.Context, d application.Deduction) (Withdrawal, error) {
	rows, err := h.withdrawals(ctx, []application.Deduction{d})
	if err != nil {
		return Withdrawal{}, requestProblem(err)
	}
	return rows[0], nil
}
