package postgres

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

func (s session) Dormitories(ctx context.Context) ([]d.Dormitory, error) {
	out, err := db.List(ctx, s.tx, "read dormitories", `SELECT id,name,gender,staff_id,archived,version FROM boarding.dormitory
 WHERE unit_id=tenancy.current_unit() AND NOT archived ORDER BY lower(name),id`, nil, func(row pgx.CollectableRow) (d.Dormitory, error) {
		var h d.Dormitory
		return h, db.Doing("scan dormitory", row.Scan(&h.ID, &h.Name, &h.Gender, &h.Staff, &h.Archived, &h.Version))
	})
	if err != nil {
		return nil, err
	}
	var dormitory value.ID
	_, err = db.List(ctx, s.tx, "read rooms", `SELECT dormitory_id,id,name,beds FROM boarding.room WHERE unit_id=tenancy.current_unit() AND NOT archived ORDER BY place,id`, nil,
		func(row pgx.CollectableRow) (r d.Room, err error) {
			if err := row.Scan(&dormitory, &r.ID, &r.Name, &r.Beds); err != nil {
				return r, db.Doing("scan room", err)
			}
			if i := slices.IndexFunc(out, func(h d.Dormitory) bool { return h.ID == dormitory }); i >= 0 {
				out[i].Rooms = append(out[i].Rooms, r)
			}
			return r, nil
		})
	return out, err
}

func (s session) SaveDormitory(ctx context.Context, h d.Dormitory) error {
	sql := `UPDATE boarding.dormitory SET name=$2,gender=$3,staff_id=$4,archived=$5,version=$6 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$6-1`
	if h.Version == 1 {
		sql = `INSERT INTO boarding.dormitory(id,name,gender,staff_id,archived,version) VALUES($1,$2,$3,$4,$5,$6)`
	}
	n, err := s.tx.Run(ctx, "save dormitory", sql, h.ID, h.Name, h.Gender, h.Staff, h.Archived, h.Version)
	if broke(err, "dormitory_name") {
		return d.ErrNameTaken
	}
	if err != nil {
		return err
	}
	if n == 0 {
		current, err := one(db.List(ctx, s.tx, "read dormitory version", `SELECT version FROM boarding.dormitory WHERE unit_id=tenancy.current_unit() AND id=$1`, []any{h.ID}, pgx.RowTo[int32]))
		if err != nil {
			return err
		}
		return &d.VersionError{Current: current}
	}
	return s.saveRooms(ctx, h)
}

func (s session) saveRooms(ctx context.Context, h d.Dormitory) error {
	ids := make([]value.ID, len(h.Rooms))
	for i, r := range h.Rooms {
		ids[i] = r.ID
		if _, err := s.tx.Run(ctx, "save room", `INSERT INTO boarding.room(id,dormitory_id,name,beds,place) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (id) DO UPDATE SET name=excluded.name,beds=excluded.beds,place=excluded.place WHERE room.dormitory_id=excluded.dormitory_id`, r.ID, h.ID, r.Name, r.Beds, i); err != nil {
			return err
		}
	}
	_, err := s.tx.Run(ctx, "archive rooms", `UPDATE boarding.room SET archived=true WHERE unit_id=tenancy.current_unit() AND dormitory_id=$1 AND NOT id=ANY($2::uuid[])`, h.ID, ids)
	return err
}

func (s session) HoldBeds(ctx context.Context) error {
	_, err := s.tx.Run(ctx, "hold beds", `SELECT pg_advisory_xact_lock(hashtextextended('boarding.resident:'||tenancy.current_unit()::text,0))`)
	return err
}

const stays = `SELECT s.student_id,s.room_id,r.dormitory_id,s.since FROM boarding.resident s
 JOIN boarding.room r ON (r.unit_id,r.id)=(s.unit_id,s.room_id) WHERE s.unit_id=tenancy.current_unit() AND s.until IS NULL`

func (s session) Stays(ctx context.Context) ([]d.Stay, error) {
	return db.List(ctx, s.tx, "read residents", stays+` ORDER BY s.student_id`, nil, pgx.RowToStructByPos[d.Stay])
}

func (s session) StayOf(ctx context.Context, student value.ID) (d.Stay, error) {
	stay, err := one(db.List(ctx, s.tx, "read resident", stays+` AND s.student_id=$1`, []any{student}, pgx.RowToStructByPos[d.Stay]))
	if errors.Is(err, d.ErrNotFound) {
		err = d.ErrNotResident
	}
	return stay, err
}

func (s session) EndStay(ctx context.Context, student, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "end stay", `UPDATE boarding.resident SET until=$3,until_by=$2 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND until IS NULL`, student, by, at)
	return err
}

func (s session) StartStay(ctx context.Context, student, room, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "start stay", `INSERT INTO boarding.resident(id,student_id,room_id,since,since_by) VALUES($1,$2,$3,$4,$5)`, value.NewID(), student, room, at, by)
	return err
}

func (s session) Conditions(ctx context.Context, on value.Date) ([]d.Condition, error) {
	return db.List(ctx, s.tx, "read who rests", `SELECT student_id,outcome,until FROM boarding.conditions($1)`, []any{on}, pgx.RowToStructByPos[d.Condition])
}
