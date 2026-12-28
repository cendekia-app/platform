// Package postgres stores gate entries and separates transient visitor names.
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
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	a "github.com/cendekia-app/platform/apps/backend/modules/security/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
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

func (s Store) Book(ctx context.Context, m d.Moment) (rows []d.Line, err error) {
	err = db.InTenantTx(ctx, s.Pool, "gate book", func(tx db.TenantTx) error {
		var e error
		rows, e = session{s, tx}.Current(ctx, m, value.ID{})
		return e
	})
	return rows, err
}

// Carry open incidents and unreturned passes into the next school day.
// The office keeps the response for its local day, without changing the report day.
func (s session) Current(ctx context.Context, m d.Moment, id value.ID) ([]d.Line, error) {
	end := m.End()
	return db.List(ctx, s.tx, "read gate entries", `SELECT snapshot,entry_day,
 CASE WHEN expires_at>$2 THEN visitor_name END,authority_id
 FROM security.gate_record r WHERE unit_id=`+db.ReadableUnit+`
 AND (entry_day>=$1 OR id=$3 OR (version=1 AND action IN ('security.visit.create','security.incident.create'))
 OR (action='security.incident.resolve' AND (snapshot->>'closed')::timestamptz <@ tstzrange($4,$5,'[)')))
 AND NOT EXISTS (SELECT 1 FROM security.gate_record later WHERE later.unit_id=r.unit_id AND later.id=r.id AND later.version>r.version)
 ORDER BY id DESC`, []any{m.Day, m.Now, id, end.AddDate(0, 0, -1), end}, pgx.RowToStructByPos[d.Line])
}

func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "change gate book", func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "bound gate lock", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
			return err
		}
		if _, err := tx.Run(ctx, "lock gate book", `SELECT pg_advisory_xact_lock(hashtextextended('security:'||tenancy.current_unit()::text,0))`); err != nil {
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

func (s session) Retry(ctx context.Context, key string, digest []byte) (d.GateSaved, bool, error) {
	var saved d.GateSaved
	var previous []byte
	err := s.tx.QueryRow(ctx, `SELECT id,version,digest FROM security.gate_record WHERE unit_id=tenancy.current_unit() AND request_key=$1`, requestKey(key)).Scan(&saved.ID, &saved.Version, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, false, nil
	}
	if err != nil {
		return saved, false, db.Doing("find gate submission", err)
	}
	if !bytes.Equal(previous, digest) {
		return d.GateSaved{}, false, a.ErrConflict
	}
	return saved, true, nil
}

func (s session) Consent(ctx context.Context, id value.ID) error {
	permitted, err := s.Privacy.CheckChildrenProcessing(ctx, s.tx, []value.ID{id}, "early_leave")
	if err != nil {
		return db.Doing("confirm early pickup consent", err)
	}
	if !permitted[id] {
		return a.ErrStudent
	}
	return nil
}

func (s session) Record(ctx context.Context, r a.Revision) error {
	line := r.Line
	e := line.Entry
	if e.Closed != nil {
		if _, err := s.tx.Run(ctx, "forget visitor", `UPDATE security.gate_record SET visitor_name=NULL WHERE unit_id=tenancy.current_unit() AND id=$1 AND visitor_name IS NOT NULL`, e.ID); err != nil {
			return err
		}
	}
	_, err := s.tx.Run(ctx, "save gate entry", `INSERT INTO security.gate_record
 (id,version,entry_day,actor_id,action,request_key,digest,snapshot,authority_id,visitor_name,expires_at,retry_until)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, e.ID, e.Version, line.Day, r.Caller.Account, r.Action, requestKey(r.Key), r.Digest, e, line.Authority, line.Name, r.Caller.End(), r.Caller.Now.Add(7*24*time.Hour))
	if err != nil {
		return err
	}
	changes, err := audit.NewValues(map[string]any{"version": e.Version})
	if err != nil {
		return db.Doing("gate metadata", err)
	}
	return db.Doing("audit gate book", s.Trail.Record(ctx, s.tx, audit.Entry{Action: r.Action, TargetType: "security.gate_record", TargetID: e.ID, Changes: changes}))
}

func Datasets() []export.Dataset {
	return []export.Dataset{{Name: "buku-gerbang", Title: "Buku gerbang", Tables: []string{"security.gate_record"}, SQL: `SELECT id AS "ID catatan",version AS "Versi",entry_day AS "Tanggal",action AS "Kegiatan",actor_id AS "ID pencatat",snapshot::text AS "Catatan" FROM security.gate_record WHERE unit_id=tenancy.current_unit() ORDER BY id,version`}}
}

func (s Store) Sweep(ctx context.Context, now time.Time) error {
	rows, err := s.Pool.Query(ctx, `SELECT * FROM security.due_gate_units()`)
	if err != nil {
		return db.Doing("discover expired visits", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return db.Doing("read expired units", err)
	}
	var result error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Subject: "security-retention"})
		result = errors.Join(result, db.InTenantTx(scoped, s.Pool, "expire gate names", func(tx db.TenantTx) error {
			_, e := tx.Run(scoped, "erase visitor names", `UPDATE security.gate_record SET visitor_name=NULL WHERE unit_id=tenancy.current_unit() AND expires_at<=$1 AND visitor_name IS NOT NULL`, now)
			if e != nil {
				return e
			}
			_, e = tx.Run(scoped, "erase expired retry keys", `UPDATE security.gate_record SET request_key=NULL,digest=NULL WHERE unit_id=tenancy.current_unit() AND retry_until<=$1 AND request_key IS NOT NULL`, now)
			return e
		}))
	}
	return result
}
