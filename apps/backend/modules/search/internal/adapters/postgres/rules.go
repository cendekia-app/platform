// Package postgres stores school rules and homeroom tasks.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

type Store struct {
	Pool  *pgxpool.Pool
	Audit audit.Service
}

func rules(ctx context.Context, tx db.TenantTx, lock bool) ([]d.Rule, error) {
	q := `SELECT kind,days,version,enabled,changed_at FROM automation_rule WHERE unit_id=` + db.ReadableUnit + ` ORDER BY kind`
	if lock {
		q += " FOR SHARE"
	}
	return db.List(ctx, tx, "read attendance rules", q, nil, pgx.RowToStructByPos[d.Rule])
}

func (s Store) Rules(ctx context.Context) (list []d.Rule, err error) {
	err = db.InTenantTx(ctx, s.Pool, "load attendance rules", func(tx db.TenantTx) error {
		var e error
		list, e = rules(ctx, tx, false)
		return e
	})
	return list, err
}

func (s Store) Save(ctx context.Context, staff value.ID, r d.Rule) (d.Rule, error) {
	err := db.InTenantTx(ctx, s.Pool, "save weekly rule", func(tx db.TenantTx) error {
		const insert = `INSERT INTO automation_rule(kind,days,enabled,changed_at,changed_by,version) VALUES($1,$2,$3,$4,$5,1) ON CONFLICT DO NOTHING`
		const update = `UPDATE automation_rule SET days=$2,enabled=$3,changed_at=$4,changed_by=$5,version=version+1 WHERE unit_id=tenancy.current_unit() AND kind=$1 AND version=$6`
		args := []any{r.Kind, r.Days, r.Enabled, r.Changed, staff}
		q := insert
		if r.Version > 0 {
			q = update
			args = append(args, r.Version)
		}
		n, err := tx.Run(ctx, "change weekly rule", q, args...)
		if err != nil {
			return err
		}
		if n == 0 {
			return d.ErrChanged
		}
		return s.Audit.Record(ctx, tx, audit.Entry{Action: "search.automation.manage", TargetType: "search.automation_rule", TargetID: staff, Note: fmt.Sprintf("%s %d %t", r.Kind, r.Days, r.Enabled)})
	})
	if err == nil {
		r.Version++
	}
	return r, err
}

func marks(ctx context.Context, tx db.TenantTx, first, last value.Date, class *value.ID) ([]d.Mark, error) {
	rows, err := attendance.DailyMarks(ctx, tx, first, last, class, nil)
	if err != nil {
		return nil, err
	}
	out := make([]d.Mark, len(rows))
	for i, m := range rows {
		out[i] = d.Mark(m)
	}
	return out, nil
}

func (s Store) Marks(ctx context.Context, first, last value.Date) (list []d.Mark, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read school marks", func(tx db.TenantTx) error {
		var e error
		list, e = marks(ctx, tx, first, last, nil)
		return e
	})
	return list, err
}

const taskFields = `SELECT id,class_id,student_id,week_of,created_on,kind,days,observed,done_at IS NOT NULL,'','' FROM follow_up WHERE unit_id=` + db.ReadableUnit

func (s Store) Tasks(ctx context.Context, classes []value.ID, since value.Date) (list []d.Task, err error) {
	err = db.InTenantTx(ctx, s.Pool, "load homeroom tasks", func(tx db.TenantTx) error {
		filter, arg := " AND created_on>=$1", any(since)
		if since.IsZero() {
			filter, arg = " AND class_id=ANY($1) AND done_at IS NULL", classes
		}
		var e error
		list, e = db.List(ctx, tx, "read follow-up", taskFields+filter+" ORDER BY created_on DESC,id", []any{arg}, pgx.RowToStructByPos[d.Task])
		return e
	})
	return list, err
}

func (s Store) Task(ctx context.Context, id value.ID, classes []value.ID) (task d.Task, err error) {
	err = db.InTenantTx(ctx, s.Pool, "open task", func(tx db.TenantTx) error {
		rows, e := db.List(ctx, tx, "read task", taskFields+" AND id=$1 AND class_id=ANY($2)", []any{id, classes}, pgx.RowToStructByPos[d.Task])
		if e != nil {
			return e
		}
		if len(rows) != 1 {
			return d.ErrMissing
		}
		task = rows[0]
		return nil
	})
	return task, err
}

func (s Store) Finish(ctx context.Context, id, staff value.ID, at time.Time) error {
	return db.InTenantTx(ctx, s.Pool, "finish task", func(tx db.TenantTx) error {
		n, err := tx.Run(ctx, "mark task done", `UPDATE follow_up SET done_by=$2,done_at=$3 WHERE unit_id=tenancy.current_unit() AND id=$1 AND done_at IS NULL`, id, staff, at)
		if err != nil || n == 0 {
			return err
		}
		return s.Audit.Record(ctx, tx, audit.Entry{Action: "search.follow_up.manage", TargetType: "search.follow_up", TargetID: id})
	})
}

// Consume serialises a save with changes to the rules it uses. Different saves
// of the same class can overlap. The weekly key admits only one assignment.
func (s Store) Consume(ctx context.Context, e event.Event, class value.ID, today value.Date) error {
	return event.Once(ctx, s.Pool, "search.weekly_attendance", e, func(ctx context.Context, t pgx.Tx) error {
		if today.IsZero() {
			return nil
		}
		tx := db.TenantTx{Tx: t}
		settings, err := rules(ctx, tx, true)
		if err != nil {
			return err
		}
		var rows []d.Mark
		first := d.Monday(today)
		for _, r := range settings {
			if !r.Enabled || e.OccurredAt.Before(r.Changed) {
				continue
			}
			if rows == nil {
				rows, err = marks(ctx, tx, first, today, &class)
				if err != nil {
					return err
				}
			}
			for _, v := range r.Crossings(rows, first) {
				if _, err = tx.Run(ctx, "assign homeroom task", `INSERT INTO follow_up(id,class_id,student_id,week_of,created_on,kind,days,observed)
     VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (unit_id,student_id,week_of,kind) DO NOTHING`,
					value.NewID(), class, v.Student, first, today, v.Kind, v.Days, v.Observed); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
