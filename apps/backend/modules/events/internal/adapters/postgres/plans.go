// Package postgres keeps private event plans.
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
	a "github.com/cendekia-app/platform/apps/backend/modules/events/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Store struct {
	Pool    *pgxpool.Pool
	Trail   audit.Service
	Privacy privacy.ChildProcessing
}
type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Plans(ctx context.Context, by d.Actor) (items []d.ProgrammeHead, err error) {
	err = db.InTenantTx(ctx, s.Pool, "event list", func(tx db.TenantTx) error {
		var e error
		items, e = db.List(ctx, tx, "read plans", `SELECT snapshot->'Head' FROM events.programme
 WHERE unit_id=`+db.ReadableUnit+` AND ($1 OR $2=ANY(committee))
 ORDER BY snapshot->'Head'->>'startsOn' DESC,id DESC`, []any{by.All, by.Staff}, pgx.RowTo[d.ProgrammeHead])
		return e
	})
	return items, err
}

func (s session) Current(ctx context.Context, id value.ID) (d.Programme, error) {
	var p d.Programme
	err := s.tx.QueryRow(ctx, `SELECT snapshot FROM events.programme WHERE unit_id=`+db.ReadableUnit+` AND id=$1`, id).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, a.ErrMissing
	}
	return p, db.Doing("read event", err)
}

func (s session) Slot(ctx context.Context, id value.ID) (d.Schedule, error) {
	slot, err := roster.ReadCalendarSlot(ctx, s.tx, id)
	if errors.Is(err, roster.ErrNotFound) {
		return d.Schedule{}, nil
	}
	return d.Schedule(slot), db.Doing("check event date", err)
}
func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "change event programme", func(tx db.TenantTx) error {
		if !write {
			return fn(session{s, tx})
		}
		if _, err := tx.Run(ctx, "bound event lock", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
			return err
		}
		if _, err := tx.Run(ctx, "lock event programme", `SELECT pg_advisory_xact_lock(hashtextextended('events:'||tenancy.current_unit()::text,0))`); err != nil {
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

func (s session) Retry(ctx context.Context, key string, digest []byte, now time.Time) (d.ProgrammeSaved, bool, error) {
	var saved d.ProgrammeSaved
	var previous []byte
	if _, err := s.tx.Run(ctx, "expire old receipts", `UPDATE events.submission SET request_key=NULL,digest=NULL WHERE unit_id=tenancy.current_unit() AND retry_until<=$1 AND request_key IS NOT NULL`, now); err != nil {
		return saved, false, err
	}
	err := s.tx.QueryRow(ctx, `SELECT programme_id,version,digest FROM events.submission WHERE unit_id=tenancy.current_unit() AND request_key=$1`, requestKey(key)).Scan(&saved.ID, &saved.Version, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, false, nil
	}
	if err != nil {
		return saved, false, db.Doing("find registration", err)
	}
	if !bytes.Equal(previous, digest) {
		return d.ProgrammeSaved{}, false, a.ErrConflict
	}
	return saved, true, nil
}

func (s session) Consent(ctx context.Context, id value.ID) error {
	permitted, err := s.Privacy.CheckChildrenProcessing(ctx, s.tx, []value.ID{id}, "school_event")
	if err != nil {
		return db.Doing("confirm event consent", err)
	}
	if !permitted[id] {
		return a.ErrStudent
	}
	return nil
}

func (s session) Record(ctx context.Context, r a.Revision) error {
	p := r.Plan
	var spent *value.Rupiah
	if p.Report != nil {
		spent = &p.Report.Spent
	}
	if p.Head.Stage != d.Cancelled {
		var used bool
		if err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM events.programme WHERE unit_id=tenancy.current_unit()
 AND calendar_id=$1 AND id<>$2 AND snapshot->'Head'->>'stage'<>'cancelled')`, p.Plan.CalendarID, p.Head.ID).Scan(&used); err != nil {
			return db.Doing("check duplicate event", err)
		}
		if used {
			return d.ErrLinked
		}
	}
	_, err := s.tx.Run(ctx, "save programme", `INSERT INTO events.programme(id,calendar_id,committee,budget,spent,snapshot)
 VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT (unit_id,id) DO UPDATE SET calendar_id=excluded.calendar_id,committee=excluded.committee,
 budget=excluded.budget,spent=excluded.spent,snapshot=excluded.snapshot`, p.Head.ID, p.Plan.CalendarID, p.Team(), p.Plan.Budget, spent, p)
	if err != nil {
		return err
	}
	_, err = s.tx.Run(ctx, "save event receipt", `INSERT INTO events.submission(id,programme_id,version,request_key,digest,retry_until)
 VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), p.Head.ID, p.Head.Version, requestKey(r.Key), r.Digest, r.Caller.Now.Add(7*24*time.Hour))
	if err != nil {
		return err
	}
	changes, err := audit.NewValues(map[string]any{"version": p.Head.Version})
	if err != nil {
		return db.Doing("event metadata", err)
	}
	return db.Doing("audit event", s.Trail.Record(ctx, s.tx, audit.Entry{Action: r.Action, TargetType: "events.programme", TargetID: p.Head.ID, Changes: changes}))
}

func Datasets() []export.Dataset {
	return []export.Dataset{
		{Name: "acara", Title: "Acara", Tables: []string{"events.programme"}, SQL: `SELECT id AS "ID acara",calendar_id AS "ID jadwal",budget AS "Anggaran",spent AS "Pengeluaran",snapshot::text AS "Rincian" FROM events.programme WHERE unit_id=tenancy.current_unit() ORDER BY id`},
		{Name: "kiriman-acara", Title: "Kiriman acara", Tables: []string{"events.submission"}, SQL: `SELECT id AS "ID kiriman",programme_id AS "ID acara",version AS "Versi" FROM events.submission WHERE unit_id=tenancy.current_unit() ORDER BY id`},
	}
}
