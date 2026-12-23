// Package postgres persists immutable revisions under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

type Guard interface {
	LockDailyRoster(context.Context, pgx.Tx) error
}
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}
type Store struct {
	Pool   *pgxpool.Pool
	Roster Guard
	Audit  Trail
}
type session struct {
	tx    pgx.Tx
	audit Trail
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && (s.Audit == nil || s.Roster == nil) {
		return d.ErrUnavailable
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if write {
			if err := s.Roster.LockDailyRoster(ctx, tx); err != nil {
				return err
			}
			// Share setting's per-unit policy writer locks until the audit and revision commit.
			for _, key := range []string{"attendance.calendar_confirmed", "attendance.correction_school_days", "attendance.holidays", "attendance.school_week"} {
				if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended(tenancy.current_unit()::text || $1, 0))`, key); err != nil {
					return fmt.Errorf("guard school calendar: %w", err)
				}
			}
		}
		return fn(session{tx, s.Audit})
	})
}

const fields = `SELECT register_id,revision,basis,marks,created_at,correct_through,fingerprint
 FROM register_revision WHERE unit_id=tenancy.current_unit() AND `

func read(row pgx.Row, hash string) (*d.Revision, error) {
	var r d.Revision
	var stored string
	err := row.Scan(&r.ID, &r.Version, &r.Basis, &r.Marks, &r.At, &r.Deadline, &stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read attendance revision: %w", err)
	}
	if hash != "" && stored != hash {
		return nil, d.ErrChanged
	}
	return &r, nil
}

func (s session) Latest(ctx context.Context, class value.ID, day value.Date) (*d.Revision, error) {
	return read(s.tx.QueryRow(ctx, fields+`class_group_id=$1 AND school_day=$2 ORDER BY revision DESC LIMIT 1`, class, day), "")
}
func (s session) Replay(ctx context.Context, actor value.ID, key, hash string) (*d.Revision, error) {
	return read(s.tx.QueryRow(ctx, fields+`actor_id=$1 AND request_key=$2`, actor, key), hash)
}
func (s session) Append(ctx context.Context, e a.Entry) error {
	r := e.Revision
	_, err := s.tx.Exec(ctx, `INSERT INTO register_revision
 (id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,correct_through,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		value.NewID(), r.ID, e.Class, e.Day, e.Semester, r.Version, e.Actor.ID, e.Key, e.Fingerprint, r.Basis, r.Marks, e.Reason, r.Deadline, r.At)
	if err != nil {
		return fmt.Errorf("append attendance revision: %w", err)
	}
	action := "attendance.register.create"
	if r.Version > 1 {
		action = "attendance.correction.create"
	}
	who, _ := tenancy.ActorFrom(ctx)
	who.Kind = tenancy.ActorUser
	who.Subject = e.Actor.ID.String()
	who.Role = "homeroom_teacher"
	if e.Actor.Principal {
		who.Role = "principal"
	}
	return s.audit.Record(tenancy.WithActor(ctx, who), s.tx, audit.Entry{
		Action: action, TargetType: "attendance.register", TargetID: r.ID, Note: e.Reason,
		Changes: []audit.Change{{Field: "marks", Secret: true}},
	})
}
