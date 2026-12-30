package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

func (s session) Covers(ctx context.Context, year value.ID, first, last value.Date) ([]d.Cover, error) {
	var until *value.Date
	if !last.IsZero() {
		until = &last
	}
	rows, err := s.tx.Query(ctx, `SELECT class_group_id, teaching_id,`+noGroup("group_id")+`,staff_id,lesson_day,first_hour,last_hour,status,`+noGroup("replacement_id")+`,`+noGroup("swap_id")+`,task,version
 FROM academic.lesson_cover WHERE unit_id=`+readable+` AND school_year_id=$1 AND lesson_day >= $2 AND ($3::date IS NULL OR lesson_day <= $3)`, year, first, until)
	if err != nil {
		return nil, failed("list lesson cover", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Cover, error) {
		var c d.Cover
		err := row.Scan(&c.Class, &c.Teaching, &c.Group, &c.Staff, &c.Day, &c.First, &c.Last, &c.Status, &c.Replacement, &c.Swap, &c.Task, &c.Version)
		c.Weekday = d.Weekday(c.Day)
		return c, failed("scan lesson cover", err)
	})
	return out, failed("list lesson cover", err)
}

func (s session) SaveCover(ctx context.Context, year value.ID, c d.Cover) error {
	return s.exec(ctx, "save lesson cover", `INSERT INTO academic.lesson_cover
 (id,school_year_id,class_group_id,teaching_id,group_id,staff_id,lesson_day,first_hour,last_hour,status,replacement_id,task,swap_id)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
 ON CONFLICT (unit_id,teaching_id,group_id,lesson_day,first_hour) DO UPDATE
 SET status=excluded.status, replacement_id=excluded.replacement_id, task=excluded.task,
 swap_id=excluded.swap_id,
 staff_id=excluded.staff_id,last_hour=excluded.last_hour,version=academic.lesson_cover.version+1`,
		value.NewID(), year, c.Class, c.Teaching, optional(c.Group), c.Staff, c.Day, c.First, c.Last, c.Status, optional(c.Replacement), c.Task, optional(c.Swap))
}
