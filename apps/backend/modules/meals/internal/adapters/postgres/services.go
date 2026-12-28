// Package postgres keeps private meal plans.
package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

type Store struct {
	Pool    *pgxpool.Pool
	Trail   audit.Service
	Privacy privacy.ChildProcessing
	Vault   people.Admissions
}
type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Week(ctx context.Context, monday value.Date) (items []d.MealService, err error) {
	err = db.InTenantTx(ctx, s.Pool, "meal week", func(tx db.TenantTx) error {
		var e error
		items, e = db.List(ctx, tx, "read week", `SELECT snapshot FROM meals.serving WHERE unit_id=`+db.ReadableUnit+`
 AND service_day BETWEEN $1 AND $2 ORDER BY service_day,id`, []any{monday, monday.AddDays(6)}, pgx.RowTo[d.MealService])
		return e
	})
	return items, err
}

func (s session) Current(ctx context.Context, id value.ID) (d.MealService, error) {
	var p d.MealService
	err := s.tx.QueryRow(ctx, `SELECT snapshot FROM meals.serving WHERE unit_id=`+db.ReadableUnit+` AND id=$1`, id).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, a.ErrMissing
	}
	return p, db.Doing("read meal", err)
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "change meal serving", func(tx db.TenantTx) error {

		if _, err := tx.Run(ctx, "bound meal lock", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
			return err
		}
		if !write {
			if _, err := tx.Run(ctx, "hold meal service", `SELECT pg_advisory_xact_lock_shared(hashtextextended('meals:'||`+db.ReadableUnit+`::text,0))`); err != nil {
				return err
			}
			return fn(session{s, tx})
		}
		if _, err := tx.Run(ctx, "lock meal serving", `SELECT pg_advisory_xact_lock(hashtextextended('meals:'||tenancy.current_unit()::text,0))`); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
}

// Keep the random submission key out of storage alongside the command's digest.
func requestKey(key string) []byte {
	digest := sha256.Sum256([]byte(key))
	return digest[:]
}

func (s session) Retry(ctx context.Context, key string, digest []byte, now time.Time) (d.MealSaved, bool, error) {
	var saved d.MealSaved
	var previous []byte
	if _, err := s.tx.Run(ctx, "expire old receipts", `UPDATE meals.meal_request SET request_key=NULL,digest=NULL WHERE unit_id=tenancy.current_unit() AND retry_until<=$1 AND request_key IS NOT NULL`, now); err != nil {
		return saved, false, err
	}
	err := s.tx.QueryRow(ctx, `SELECT serving_id,version,digest FROM meals.meal_request WHERE unit_id=tenancy.current_unit() AND request_key=$1`, requestKey(key)).Scan(&saved.ID, &saved.Version, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, false, nil
	}
	if err != nil {
		return saved, false, db.Doing("find meal request", err)
	}
	if !bytes.Equal(previous, digest) {
		return d.MealSaved{}, false, a.ErrConflict
	}
	return saved, true, nil
}

func (s session) Allergies(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	permitted, err := s.Privacy.CheckChildrenProcessing(ctx, s.tx, ids, "school_meals")
	if err != nil {
		return nil, db.Doing("check meal consent", err)
	}
	allowed := make([]value.ID, 0, len(ids))
	for _, id := range ids {
		if permitted[id] {
			allowed = append(allowed, id)
		}
	}
	answers, err := people.ReadMealAllergies(ctx, s.tx, s.Vault, allowed)
	return answers, db.Doing("check allergies", err)
}

func (s session) Record(ctx context.Context, r a.Revision) error {
	p := r.Meal
	if p.Cancellation == nil {
		var used bool
		if err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM meals.serving WHERE unit_id=tenancy.current_unit()
 AND service_day=$1 AND slot=$2 AND source=$3 AND id<>$4 AND active)`, p.Plan.Day, p.Plan.Slot, p.Plan.Source, p.ID).Scan(&used); err != nil {
			return db.Doing("check duplicate meal", err)
		}
		if used {
			return d.ErrDuplicate
		}
	}
	active := p.Cancellation == nil && (p.Closing == nil || p.Receipt.Check != "stop")
	_, err := s.tx.Run(ctx, "save meal", `INSERT INTO meals.serving(id,service_day,slot,source,active,snapshot)
 VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(unit_id,id) DO UPDATE SET service_day=excluded.service_day,slot=excluded.slot,
 source=excluded.source,active=excluded.active,snapshot=excluded.snapshot`, p.ID, p.Plan.Day, p.Plan.Slot, p.Plan.Source, active, p)
	if err != nil {
		return err
	}
	_, err = s.tx.Run(ctx, "save meal request", `INSERT INTO meals.meal_request(id,serving_id,version,request_key,digest,retry_until)
 VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), p.ID, p.Version, requestKey(r.Key), r.Digest, r.Caller.Now.Add(7*24*time.Hour))
	if err != nil {
		return err
	}
	changes, err := audit.NewValues(map[string]any{"version": p.Version})
	if err != nil {
		return db.Doing("meal metadata", err)
	}
	return db.Doing("audit meal", s.Trail.Record(ctx, s.tx, audit.Entry{Action: r.Action, TargetType: "meals.serving", TargetID: p.ID, Changes: changes}))
}

func Datasets() []export.Dataset {
	return []export.Dataset{
		{Name: "porsi", Title: "Pembagian makanan", Tables: []string{"meals.serving"}, SQL: `SELECT id AS "ID pembagian",service_day AS "Tanggal",snapshot::text AS "Rincian" FROM meals.serving WHERE unit_id=tenancy.current_unit() ORDER BY service_day,id`},
		{Name: "kiriman-porsi", Title: "Kiriman pembagian makanan", Tables: []string{"meals.meal_request"}, SQL: `SELECT id AS "ID kiriman",serving_id AS "ID pembagian",version AS "Versi" FROM meals.meal_request WHERE unit_id=tenancy.current_unit() ORDER BY id`},
	}
}
