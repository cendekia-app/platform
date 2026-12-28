package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

const holidays = `SELECT id,name,message,dormitories,from_at,due_at,cancelled,version FROM boarding.holiday WHERE unit_id=tenancy.current_unit()`

func scanHoliday(row pgx.CollectableRow) (d.Holiday, error) {
	var h d.Holiday
	return h, db.Doing("scan holiday", row.Scan(&h.ID, &h.Name, &h.Message, &h.Dormitories, &h.From, &h.Due, &h.Cancelled, &h.Version))
}

func (s session) Holidays(ctx context.Context, after time.Time) ([]d.Holiday, error) {
	return db.List(ctx, s.tx, "read holidays", holidays+` AND NOT cancelled AND due_at>$1 ORDER BY from_at,id`, []any{after}, scanHoliday)
}

func (s session) Holiday(ctx context.Context, id value.ID) (d.Holiday, error) {
	return one(db.List(ctx, s.tx, "read holiday", holidays+` AND id=$1 FOR SHARE`, []any{id}, scanHoliday))
}

func (s session) SaveHoliday(ctx context.Context, h d.Holiday, by value.ID, at time.Time) error {
	sql := `UPDATE boarding.holiday SET name=$2,message=$3,dormitories=$4,from_at=$5,due_at=$6,cancelled=$7,version=$8
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$8-1 AND NOT cancelled`
	if h.Version == 1 {
		sql = `INSERT INTO boarding.holiday(id,name,message,dormitories,from_at,due_at,cancelled,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`
	}
	n, err := s.tx.Run(ctx, "save holiday", sql, h.ID, h.Name, h.Message, h.Dormitories, h.From, h.Due, h.Cancelled, h.Version)
	if broke(err, "holiday_once") {
		return d.ErrSameHoliday
	}
	if err != nil {
		return err
	}
	if n == 0 {
		now, err := s.Holiday(ctx, h.ID)
		if err != nil {
			return err
		}
		return &d.VersionError{Current: now.Version}
	}
	if h.Cancelled {
		return s.callOff(ctx, h.ID, by, at)
	}
	_, err = s.tx.Run(ctx, "move leaves of a holiday", `UPDATE boarding.leave SET reason=$2,begins_on=$3,due_at=$4
 WHERE unit_id=tenancy.current_unit() AND holiday_id=$1 AND state IN ('asked','outside')`, h.ID, h.Name, value.DayOf(h.From), h.Due)
	return err
}

func (s session) callOff(ctx context.Context, holiday, by value.ID, at time.Time) error {
	away, err := one(db.List(ctx, s.tx, "count pupils away", `SELECT count(*) FROM boarding.leave WHERE unit_id=tenancy.current_unit() AND holiday_id=$1 AND state='outside'`, []any{holiday}, pgx.RowTo[int]))
	if err != nil {
		return err
	}
	if away > 0 {
		return d.ErrHolidayUsed
	}
	_, err = s.tx.Run(ctx, "end pickups of a holiday", `UPDATE boarding.leave SET state='cancelled',cancelled_by=$2,cancelled_at=$3
 WHERE unit_id=tenancy.current_unit() AND holiday_id=$1 AND state='asked'`, holiday, by, at)
	return err
}
