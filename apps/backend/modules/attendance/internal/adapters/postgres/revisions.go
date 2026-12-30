// Package postgres persists immutable revisions under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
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
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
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
	if err != nil {
		return fmt.Errorf("attendance transaction: %w", err)
	}
	return nil
}

const fields = `SELECT register_id,revision,basis,marks,created_at,correct_through,voided,fingerprint
 FROM register_revision WHERE unit_id=tenancy.current_unit() AND `

func read(row pgx.Row, hash string) (*d.Revision, error) {
	var r d.Revision
	var stored string
	err := row.Scan(&r.ID, &r.Version, &r.Basis, &r.Marks, &r.At, &r.Deadline, &r.Voided, &stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read attendance revision: %w", err)
	}
	if hash != "" && stored != hash {
		return nil, d.ErrReused
	}
	return &r, nil
}

func (s session) Latest(ctx context.Context, class value.ID, day value.Date) (*d.Revision, error) {
	return read(s.tx.QueryRow(ctx, fields+`class_group_id=$1 AND school_day=$2 ORDER BY revision DESC LIMIT 1`, class, day), "")
}
func (s session) Replay(ctx context.Context, actor value.ID, key, hash string) (*d.Revision, error) {
	return read(s.tx.QueryRow(ctx, fields+`actor_id=$1 AND request_key=$2`, actor, key), hash)
}

// OnDay returns the latest register of every class on a day, keyed by class.
func (s session) OnDay(ctx context.Context, day value.Date) (map[value.ID]*d.Revision, error) {
	return latest[value.ID](ctx, s.tx, `SELECT DISTINCT ON (class_group_id) class_group_id,register_id,revision,basis,marks,created_at,correct_through,voided
 FROM register_revision WHERE unit_id=`+db.ReadableUnit+` AND school_day=$1 ORDER BY class_group_id,revision DESC`, day)
}

func (s session) LastDay(ctx context.Context, first, last value.Date) (*value.Date, error) {
	var day *value.Date
	if err := s.tx.QueryRow(ctx, `SELECT max(school_day) FROM register_revision
 WHERE unit_id=`+db.ReadableUnit+` AND school_day BETWEEN $1 AND $2`, first, last).Scan(&day); err != nil {
		return nil, fmt.Errorf("read last register day: %w", err)
	}
	return day, nil
}

// Between returns a class's latest register for each day of a period, keyed by day.
func (s session) Between(ctx context.Context, class value.ID, first, last value.Date) (map[value.Date]*d.Revision, error) {
	return latest[value.Date](ctx, s.tx, `SELECT DISTINCT ON (school_day) school_day,register_id,revision,basis,marks,created_at,correct_through,voided
 FROM register_revision WHERE unit_id=`+db.ReadableUnit+` AND class_group_id=$1 AND school_day BETWEEN $2 AND $3 ORDER BY school_day,revision DESC`, class, first, last)
}

func latest[K comparable](ctx context.Context, tx pgx.Tx, query string, args ...any) (map[K]*d.Revision, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read attendance revisions: %w", err)
	}
	defer rows.Close()
	out := map[K]*d.Revision{}
	for rows.Next() {
		var key K
		var r d.Revision
		if err := rows.Scan(&key, &r.ID, &r.Version, &r.Basis, &r.Marks, &r.At, &r.Deadline, &r.Voided); err != nil {
			return nil, fmt.Errorf("scan attendance revision: %w", err)
		}
		out[key] = &r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read attendance revisions: %w", err)
	}
	return out, nil
}

func (s session) Append(ctx context.Context, e a.Entry) error {
	r := e.Revision
	_, err := s.tx.Exec(ctx, `INSERT INTO register_revision
 (id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,correct_through,created_at,voided)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		value.NewID(), r.ID, e.Class, e.Day, e.Semester, r.Version, e.Actor.ID, e.Key, e.Fingerprint, r.Basis, r.Marks, e.Reason, r.Deadline, r.At, r.Voided)
	if err != nil {
		return fmt.Errorf("append attendance revision: %w", err)
	}
	scope, _ := tenancy.From(ctx)
	saved, err := event.New(d.RegisterSaved, scope.Unit, r.At, d.RegisterSavedV1{Version: 1, Class: e.Class, Day: e.Day})
	if err != nil {
		return fmt.Errorf("encode saved register: %w", err)
	}
	if err = event.Publish(ctx, s.tx, "attendance", saved); err != nil {
		return fmt.Errorf("publish saved register: %w", err)
	}
	action := "attendance.register.create"
	if r.Version > 1 {
		action = "attendance.correction.create"
	}
	note := e.Reason
	if e.Late {
		note = "late_entry"
	}
	return s.audit.Record(acting(ctx, e.Actor), s.tx, audit.Entry{
		Action: action, TargetType: "attendance.register", TargetID: r.ID, Note: note,
		Changes: []audit.Change{{Field: "marks", Secret: true}},
	})
}

// acting names the signed-in person and their attendance role on an audit entry.
func acting(ctx context.Context, actor a.Actor) context.Context {
	who, _ := tenancy.ActorFrom(ctx)
	who.Kind = tenancy.ActorUser
	who.Subject = actor.ID.String()
	who.Role = "homeroom_teacher"
	if actor.Principal {
		who.Role = "principal"
	}
	return tenancy.WithActor(ctx, who)
}

// AllBetween returns the latest register of every class for each day of a period.
func (s session) AllBetween(ctx context.Context, first, last value.Date) (map[d.ClassDate]*d.Revision, error) {
	rows, err := s.tx.Query(ctx, `SELECT DISTINCT ON (class_group_id,school_day) class_group_id,school_day,register_id,revision,basis,marks,created_at,correct_through,voided
 FROM register_revision WHERE unit_id=`+db.ReadableUnit+` AND school_day BETWEEN $1 AND $2 ORDER BY class_group_id,school_day,revision DESC`, first, last)
	if err != nil {
		return nil, fmt.Errorf("read attendance revisions: %w", err)
	}
	defer rows.Close()
	out := map[d.ClassDate]*d.Revision{}
	for rows.Next() {
		var key d.ClassDate
		var r d.Revision
		if err := rows.Scan(&key.Class, &key.Day, &r.ID, &r.Version, &r.Basis, &r.Marks, &r.At, &r.Deadline, &r.Voided); err != nil {
			return nil, fmt.Errorf("scan attendance revision: %w", err)
		}
		out[key] = &r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read attendance revisions: %w", err)
	}
	return out, nil
}

// DailyMarks projects only the latest revision, before filtering for a pupil.
// Nil filters are for a principal's preview of the school's registers.
func DailyMarks(ctx context.Context, tx db.TenantTx, first, last value.Date, class, student *value.ID) ([]d.DailyMark, error) {
	return db.List(ctx, tx, "read accepted marks", `WITH current_days AS (
 SELECT DISTINCT ON (class_group_id, school_day) class_group_id,school_day,marks,voided
 FROM attendance.register_revision WHERE unit_id=`+db.ReadableUnit+` AND school_day BETWEEN $1 AND $2
 AND ($3::uuid IS NULL OR class_group_id=$3)
 ORDER BY class_group_id,school_day,revision DESC
 )
 SELECT class_group_id,(mark->>'studentId')::uuid,school_day,mark->>'status',coalesce((mark->>'late')::boolean,false)
 FROM current_days CROSS JOIN LATERAL jsonb_array_elements(marks) mark
 WHERE NOT voided AND ($4::uuid IS NULL OR (mark->>'studentId')::uuid=$4)
 ORDER BY school_day,class_group_id,mark->>'studentId'`, []any{first, last, class, student}, pgx.RowToStructByPos[d.DailyMark])
}
