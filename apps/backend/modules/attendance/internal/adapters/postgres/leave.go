package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

const leaveFields = `id,student_id,kind,first_day,last_day,reason,sent_at,cancelled_at IS NOT NULL FROM attendance.leave_notice `

func readLeaves(ctx context.Context, tx pgx.Tx, query string, args ...any) ([]d.Leave, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query leave notices: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[d.Leave])
	if err != nil {
		return nil, fmt.Errorf("scan leave notices: %w", err)
	}
	return out, nil
}

// Leaves returns the notices about these pupils that end on or after from, newest first.
func (s session) Leaves(ctx context.Context, students []value.ID, from value.Date) ([]d.Leave, error) {
	return readLeaves(ctx, s.tx, "SELECT "+leaveFields+`WHERE unit_id=tenancy.current_unit() AND student_id=ANY($1::uuid[]) AND last_day>=$2 AND cancelled_at IS NULL
 ORDER BY sent_at DESC,id DESC LIMIT 500`, students, from)
}

func (s session) LeavesOn(ctx context.Context, students []value.ID, day value.Date) ([]d.Leave, error) {
	return readLeaves(ctx, s.tx, "SELECT DISTINCT ON (student_id) "+leaveFields+`WHERE unit_id=tenancy.current_unit()
 AND student_id=ANY($1::uuid[]) AND $2::date BETWEEN first_day AND last_day AND cancelled_at IS NULL
 ORDER BY student_id,sent_at DESC,id DESC`, students, day)
}

// family runs fn in the scope of a guardian's request, whose policies limit every row to their own.
func (s Store) family(ctx context.Context, fn func(pgx.Tx) error) error {
	if err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	}); err != nil {
		return fmt.Errorf("leave notice transaction: %w", err)
	}
	return nil
}

func (s Store) ChildLeaves(ctx context.Context) (out []d.Leave, err error) {
	err = s.family(ctx, func(tx pgx.Tx) error {
		out, err = readLeaves(ctx, tx, "SELECT "+leaveFields+`WHERE unit_id=tenancy.family_unit() ORDER BY sent_at DESC,id DESC LIMIT 50`)
		return err
	})
	return out, err
}

// ActiveChildLeaves needs only one notice per interval to explain absences, regardless of list pagination.
func (s Store) ActiveChildLeaves(ctx context.Context, from, to value.Date) (out []d.Leave, err error) {
	err = s.family(ctx, func(tx pgx.Tx) error {
		out, err = readLeaves(ctx, tx, "SELECT DISTINCT ON (first_day,last_day) "+leaveFields+`WHERE unit_id=tenancy.family_unit()
 AND cancelled_at IS NULL AND last_day >= $1 AND first_day <= $2 ORDER BY first_day,last_day,sent_at DESC,id DESC`, from, to)
		return err
	})
	return out, err
}

func (s Store) SendLeave(ctx context.Context, l d.Leave, key string) (saved d.Leave, again bool, err error) {
	err = s.family(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO attendance.leave_notice(id,unit_id,student_id,guardian_id,kind,first_day,last_day,reason,submission_key,sent_at)
 VALUES($1,tenancy.family_unit(),tenancy.family_child(),tenancy.family_guardian(),$2,$3,$4,$5,$6,$7)
 ON CONFLICT (unit_id,student_id,guardian_id,submission_key) DO NOTHING`, l.ID, l.Kind, l.First, l.Last, l.Reason, key, l.SentAt)
		if err != nil {
			return fmt.Errorf("write leave notice: %w", err)
		}
		if again = tag.RowsAffected() == 0; !again {
			if err := s.recordLeave(ctx, tx, "create", l.ID); err != nil {
				return err
			}
		}
		saved, err = oneLeave(ctx, tx, `WHERE unit_id=tenancy.family_unit() AND submission_key=$1`, key)
		return err
	})
	return saved, again, err
}

func (s Store) CancelLeave(ctx context.Context, id value.ID, today value.Date, at time.Time) (saved d.Leave, err error) {
	err = s.family(ctx, func(tx pgx.Tx) error {
		saved, err = oneLeave(ctx, tx, `WHERE unit_id=tenancy.family_unit() AND id=$1 FOR UPDATE`, id)
		if err != nil || saved.Cancelled {
			return err
		}
		if saved.Last.Before(today) {
			return d.ErrLeaveOver
		}
		if _, err := tx.Exec(ctx, `UPDATE attendance.leave_notice SET cancelled_at=$2 WHERE unit_id=tenancy.family_unit() AND id=$1`, id, at); err != nil {
			return fmt.Errorf("cancel leave notice: %w", err)
		}
		saved.Cancelled = true
		return s.recordLeave(ctx, tx, "cancel", id)
	})
	return saved, err
}

func oneLeave(ctx context.Context, tx pgx.Tx, where string, args ...any) (d.Leave, error) {
	rows, err := tx.Query(ctx, "SELECT "+leaveFields+where, args...)
	if err != nil {
		return d.Leave{}, fmt.Errorf("query leave notice: %w", err)
	}
	l, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[d.Leave])
	if errors.Is(err, pgx.ErrNoRows) {
		return l, d.ErrLeaveUnknown
	}
	if err != nil {
		return l, fmt.Errorf("scan leave notice: %w", err)
	}
	return l, nil
}

func (s Store) recordLeave(ctx context.Context, tx pgx.Tx, what string, id value.ID) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	if err := s.Audit.Record(ctx, tx, audit.Entry{Action: "attendance.leave_notice." + what, TargetType: "attendance.leave_notice", TargetID: id,
		Changes: []audit.Change{{Field: "reason", Secret: true}}}); err != nil {
		return fmt.Errorf("audit leave notice: %w", err)
	}
	return nil
}
