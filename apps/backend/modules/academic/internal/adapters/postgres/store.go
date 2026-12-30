// Package postgres keeps subjects and teaching rows under the caller's tenant scope.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx pgx.Tx
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
	if err != nil {
		return fmt.Errorf("academic transaction: %w", err)
	}
	return nil
}

func failed(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

func (s session) exec(ctx context.Context, what, query string, args ...any) error {
	_, err := s.tx.Exec(ctx, query, args...)
	return failed(what, err)
}

func (s session) Subjects(ctx context.Context) ([]d.Subject, error) {
	rows, err := s.tx.Query(ctx, `SELECT id,code,name,name_ar,name_en,scale,grade_limits,category,reporting,position,archived_at IS NOT NULL,version FROM academic.subject
 WHERE unit_id=`+readable+` ORDER BY archived_at IS NOT NULL,position,name,id LIMIT 300`)
	if err != nil {
		return nil, failed("list subjects", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Subject, error) {
		var x d.Subject
		err := row.Scan(&x.ID, &x.Code, &x.Name, &x.NameArabic, &x.NameEnglish, &x.Scale, &x.GradeLimits, &x.Category, &x.Reporting, &x.Position, &x.Archived, &x.Version)
		return x, failed("scan subject", err)
	})
	return out, failed("list subjects", err)
}

func (s session) AddSubject(ctx context.Context, x d.Subject) error {
	err := s.exec(ctx, "add subject", `INSERT INTO academic.subject(id,code,name,category,reporting,position,name_ar,name_en,scale,grade_limits) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,coalesce($10::integer[],'{}'))`,
		x.ID, x.Code, x.Name, x.Category, x.Reporting, x.Position, x.NameArabic, x.NameEnglish, x.Scale, x.GradeLimits)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return d.ErrTaken
	}
	return err
}

func (s session) SaveSubject(ctx context.Context, x d.Subject) error {
	tag, err := s.tx.Exec(ctx, `UPDATE academic.subject SET name=$2,category=$3,reporting=$4,position=$5,name_ar=$8,name_en=$9,scale=$10,grade_limits=coalesce($11::integer[],'{}'),
 archived_at=CASE WHEN $6 THEN coalesce(archived_at,now()) END,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$7`,
		x.ID, x.Name, x.Category, x.Reporting, x.Position, x.Archived, x.Version, x.NameArabic, x.NameEnglish, x.Scale, x.GradeLimits)
	if err == nil && tag.RowsAffected() == 0 {
		return &d.VersionError{Current: x.Version + 1}
	}
	return failed("save subject", err)
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

func (s session) Teaching(ctx context.Context, f a.Filter) ([]d.Teaching, error) {
	rows, err := s.tx.Query(ctx, `SELECT t.id,t.school_year_id,t.class_group_id,t.staff_id,s.id,s.code,s.name,s.name_ar,s.name_en,s.scale,s.grade_limits,s.category,s.reporting,s.position,s.archived_at IS NOT NULL,s.version
 FROM academic.teaching t JOIN academic.subject s ON (s.unit_id,s.id)=(t.unit_id,t.subject_id)
 WHERE t.unit_id=`+readable+` AND (t.active OR $5) AND ($1::uuid IS NULL OR t.id=$1) AND ($2::uuid IS NULL OR t.school_year_id=$2)
 AND ($3::uuid IS NULL OR t.class_group_id=$3) AND ($4::uuid IS NULL OR t.staff_id=$4) ORDER BY t.class_group_id,s.position,s.name,s.id`,
		optional(f.ID), optional(f.Year), optional(f.Class), optional(f.Staff), f.IncludeInactive)
	if err != nil {
		return nil, failed("list teaching", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Teaching, error) {
		var t d.Teaching
		x := &t.Subject
		err := row.Scan(&t.ID, &t.SchoolYear, &t.Class, &t.Staff, &x.ID, &x.Code, &x.Name, &x.NameArabic, &x.NameEnglish, &x.Scale, &x.GradeLimits, &x.Category, &x.Reporting, &x.Position, &x.Archived, &x.Version)
		return t, failed("scan teaching", err)
	})
	return out, failed("list teaching", err)
}

func (s session) PlanVersions(ctx context.Context) (map[value.ID]int32, error) {
	rows, err := s.tx.Query(ctx, `SELECT class_group_id,version FROM academic.class_plan WHERE unit_id=`+readable)
	if err != nil {
		return nil, failed("read class plans", err)
	}
	out := map[value.ID]int32{}
	var id value.ID
	var version int32
	_, err = pgx.ForEachRow(rows, []any{&id, &version}, func() error { out[id] = version; return nil })
	return out, failed("read class plans", err)
}

func (s session) HoldPlan(ctx context.Context, class value.ID) (int32, error) {
	// The class may have no row to lock yet.
	if err := s.exec(ctx, "hold class plan", `SELECT pg_advisory_xact_lock(hashtextextended('academic.class_plan'||tenancy.current_unit()::text||$1::text,0))`, class); err != nil {
		return 0, err
	}
	var version int32
	err := s.tx.QueryRow(ctx, `SELECT version FROM academic.class_plan WHERE unit_id=tenancy.current_unit() AND class_group_id=$1`, class).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return version, failed("read class plan", err)
}

func (s session) SavePlan(ctx context.Context, class a.Class, posts []d.Post) error {
	if err := s.exec(ctx, "save class plan", `INSERT INTO academic.class_plan(class_group_id) VALUES($1)
 ON CONFLICT (unit_id,class_group_id) DO UPDATE SET version=academic.class_plan.version+1`, class.ID); err != nil {
		return err
	}
	ids, subjects, staff := make([]value.ID, len(posts)), make([]value.ID, len(posts)), make([]value.ID, len(posts))
	for i, p := range posts {
		ids[i], subjects[i], staff[i] = value.NewID(), p.Subject, p.Staff
	}
	if err := s.exec(ctx, "remove teaching", `UPDATE academic.teaching SET active=false WHERE unit_id=tenancy.current_unit() AND class_group_id=$1 AND active
 AND subject_id<>ALL($2::uuid[])`, class.ID, subjects); err != nil {
		return err
	}
	if err := s.exec(ctx, "drop lessons of removed teaching", `DELETE FROM academic.lesson l USING academic.teaching t
 WHERE l.unit_id=tenancy.current_unit() AND l.class_group_id=$1 AND (t.unit_id,t.id)=(l.unit_id,l.teaching_id) AND NOT t.active`, class.ID); err != nil {
		return err
	}
	return s.exec(ctx, "save teaching", `INSERT INTO academic.teaching(id,school_year_id,class_group_id,subject_id,staff_id)
 SELECT i,$1,$2,s,p FROM unnest($3::uuid[],$4::uuid[],$5::uuid[]) AS x(i,s,p)
 ON CONFLICT (unit_id,class_group_id,subject_id) DO UPDATE SET staff_id=excluded.staff_id,active=true`, class.SchoolYear, class.ID, ids, subjects, staff)
}

func (s session) Record(ctx context.Context, c a.Change) error {
	e := audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID}
	for _, field := range slices.Sorted(maps.Keys(c.Fields)) {
		v, err := json.Marshal(c.Fields[field])
		if err != nil {
			return fmt.Errorf("audit academic: %w", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: field, New: v})
	}
	return failed("audit academic", s.Audit.Record(ctx, s.tx, e))
}
