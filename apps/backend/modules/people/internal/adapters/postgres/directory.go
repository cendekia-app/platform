package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func (s *StudentStore) Directory(ctx context.Context, ids []value.ID) ([]StudentDirectoryRow, error) {
	var rows []StudentDirectoryRow
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		var err error
		rows, err = New(tx).StudentDirectory(ctx, StudentDirectoryParams{UnitID: unit, Ids: ids})
		if err != nil {
			return fmt.Errorf("student directory: %w", err)
		}
		return nil
	})
	return rows, err
}

func (s *StudentStore) History(ctx context.Context, id value.ID) ([]application.HistoryEntry, error) {
	var out []application.HistoryEntry
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		rows, err := New(tx).StatusHistory(ctx, StatusHistoryParams{UnitID: unit, StudentID: id})
		if err != nil {
			return fmt.Errorf("status history: %w", err)
		}
		if len(rows) == 0 {
			return domain.ErrNotFound
		}
		out = make([]application.HistoryEntry, len(rows))
		for i, r := range rows {
			out[i] = application.HistoryEntry{ID: r.ID, CreatedAt: r.CreatedAt.Time, Destination: idOf(r.DestinationUnitID), School: r.DestinationSchoolName.String, Reverses: idOf(r.ReversesEntryID), StatusEntry: domain.StatusEntry{Event: domain.StatusEvent(r.Event), From: domain.StudentStatus(r.FromStatus.String), To: domain.StudentStatus(r.ToStatus), EffectiveOn: db.ReadDate(r.EffectiveOn), WithdrawalReason: domain.WithdrawalReason(r.WithdrawalReason.String), Note: r.Note.String}}
		}
		return nil
	})
	return out, err
}

func idOf(v pgtype.UUID) *value.ID {
	if !v.Valid {
		return nil
	}
	return new(value.ID(v.Bytes))
}

// Admit uses the same transaction and foundation lock as the subsequent insert.
func (w *writer) Admit(ctx context.Context, adding int32, on value.Date) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Foundation == (value.ID{}) || w.store.Quota == nil {
		return application.ErrUnavailable
	}
	if err := w.q.LockStudents(ctx, "people.quota:"+scope.Foundation.String()); err != nil {
		return fmt.Errorf("lock student quota: %w", err)
	}
	n, err := w.q.ActiveTotal(ctx, scope.Foundation)
	if err != nil {
		return fmt.Errorf("student count: %w", err)
	}
	err = w.store.Quota.CheckStudentQuota(ctx, n, adding, on)
	var quota *entitlement.QuotaError
	if errors.As(err, &quota) {
		return &domain.StudentQuotaError{Limit: quota.Limit}
	}
	if errors.Is(err, entitlement.ErrQuotaExceeded) {
		return domain.ErrStudentQuotaExceeded
	}
	return err
}

// ActiveTotal sums active_student_total across every unit of foundation under
// the caller's tenant scope.
func (s *StudentStore) ActiveTotal(ctx context.Context, foundation value.ID) (int32, error) {
	var total int32
	err := s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		var err error
		total, err = New(tx).ActiveTotal(ctx, foundation)
		if err != nil {
			return fmt.Errorf("active students in foundation: %w", err)
		}
		return nil
	})
	return total, err
}
