package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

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

// maker is who asked for something and when, which decides who may answer it (spec 0013 BR-001).
type maker struct {
	Staff value.ID
	At    time.Time
}

// makerFacts are optional: a row may describe a write that already committed, so a failed lookup is logged and its
// field omitted.
type makerFacts struct {
	Name *string
	You  *bool
}

type debitFacts struct {
	makerFacts
	Student *string
}

func debitMakers(rows []application.Deduction) []maker {
	out := make([]maker, len(rows))
	for i, d := range rows {
		out[i] = maker{Staff: d.RequestedBy, At: d.RequestedAt}
	}
	return out
}

// makers says who asked and whether it was the caller. You stays absent when the caller cannot be identified.
func (h *Savings) makers(ctx context.Context, rows []maker) []makerFacts {
	out := make([]makerFacts, len(rows))
	h.markMakers(ctx, rows, out)
	h.nameMakers(ctx, rows, out)
	return out
}

func (h *Savings) markMakers(ctx context.Context, rows []maker, out []makerFacts) {
	if len(rows) == 0 || h.Requests.Roles == nil {
		return
	}
	staff, err := h.Requests.Roles.CurrentStaff(ctx)
	// Forbidden means the caller has no staff record, so they asked for nothing.
	if err != nil && !errors.Is(err, authz.ErrForbidden) {
		lookupFailed(ctx, err)
		return
	}
	for i, r := range rows {
		mine := staff != (value.ID{}) && r.Staff == staff
		out[i].You = &mine
	}
}

// nameMakers leaves a person unnamed when the staff record is gone.
func (h *Savings) nameMakers(ctx context.Context, rows []maker, out []makerFacts) {
	if h.Names == nil {
		return
	}
	names := map[value.ID]string{}
	for i, r := range rows {
		name, seen := names[r.Staff]
		if !seen {
			info, err := h.Names.Staff(ctx, r.Staff, value.DayOf(r.At))
			if err != nil && !errors.Is(err, people.ErrNotFound) {
				lookupFailed(ctx, err)
				return
			}
			name = info.FullName
			names[r.Staff] = name
		}
		if name != "" {
			out[i].Name = &name
		}
	}
}

func (h *Savings) nameStudents(ctx context.Context, rows []application.Deduction, out []debitFacts) {
	if h.Names == nil || len(rows) == 0 {
		return
	}
	ids := make([]people.StudentID, len(rows))
	for i, d := range rows {
		ids[i] = d.StudentID
	}
	students, err := h.Names.StudentsByIDs(ctx, ids)
	if err != nil {
		lookupFailed(ctx, err)
		return
	}
	names := make(map[value.ID]string, len(students))
	for _, s := range students {
		names[s.ID] = s.FullName
	}
	for i, d := range rows {
		if name, ok := names[d.StudentID]; ok {
			out[i].Student = &name
		}
	}
}

func (h *Savings) debitFacts(ctx context.Context, rows []application.Deduction) []debitFacts {
	out := make([]debitFacts, len(rows))
	for i, f := range h.makers(ctx, debitMakers(rows)) {
		out[i].makerFacts = f
	}
	h.nameStudents(ctx, rows, out)
	return out
}

// recordRead puts a read of students' money on record. Per spec 0009 FR-010/FR-011 it runs before any row leaves the
// server; if auditing fails, no data is returned and the caller gets 503 audit-unavailable.
func (h *Savings) recordRead(ctx context.Context, op, target string, ids []value.ID) error {
	if h.Receipts.Audit == nil {
		return domain.ErrAuditUnavailable
	}
	if len(ids) == 0 {
		return nil
	}
	var count int32
	for range ids {
		count++
	}
	if err := h.Receipts.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: target, TargetIDs: ids, TargetCount: count}); err != nil {
		lookupFailed(ctx, err)
		return fmt.Errorf("record %s read: %w", target, domain.ErrAuditUnavailable)
	}
	return nil
}

func debitIDs(rows []application.Deduction) []value.ID {
	ids := make([]value.ID, len(rows))
	for i, d := range rows {
		ids[i] = d.ID
	}
	return ids
}

// viewedDebits is debitFacts for a read: nothing is returned unless the read is on record.
func (h *Savings) viewedDebits(ctx context.Context, op, kind string, rows []application.Deduction) ([]debitFacts, error) {
	if err := h.recordRead(ctx, op, "finance."+kind, debitIDs(rows)); err != nil {
		return nil, err
	}
	return h.debitFacts(ctx, rows), nil
}

// writtenDebits is debitFacts for a committed write (including replays). Names are attached only after a sensitive
// read is recorded (spec 0009 FR-010/BR-002); if auditing fails after the write committed, the money result still
// reaches the desk without the names.
func (h *Savings) writtenDebits(ctx context.Context, op, kind string, rows []application.Deduction) []debitFacts {
	if err := h.recordRead(ctx, op, "finance."+kind, debitIDs(rows)); err != nil {
		marked := make([]makerFacts, len(rows))
		h.markMakers(ctx, debitMakers(rows), marked)
		out := make([]debitFacts, len(rows))
		for i, f := range marked {
			out[i].makerFacts = f
		}
		return out
	}
	return h.debitFacts(ctx, rows)
}

func (h *Savings) writtenWithdrawal(ctx context.Context, op string, d application.Deduction) Withdrawal {
	return withdrawalBody(d, h.writtenDebits(ctx, op, "withdrawal", []application.Deduction{d})[0])
}

func (h *Savings) writtenDeduction(ctx context.Context, op string, d application.Deduction) Deduction {
	return deductionBody(d, h.writtenDebits(ctx, op, "deduction", []application.Deduction{d})[0])
}

// lookupFailed records the error type only, since a directory error can carry personal data.
func lookupFailed(ctx context.Context, err error) {
	slog.WarnContext(ctx, "request detail lookup failed", "error_type", fmt.Sprintf("%T", err))
}
