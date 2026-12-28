// Package postgres keeps each school's dispatch log and its guardian projection.
package postgres

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	a "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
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

// The current assignment, not the assignment on an old version, controls visibility.
const latest = `WITH current_routes AS (
 SELECT DISTINCT ON (route_id) route_id, attendant_id, snapshot FROM transport.shuttle_revision
 WHERE unit_id=` + db.ReadableUnit + ` ORDER BY route_id DESC, version DESC
) SELECT snapshot FROM current_routes WHERE `

func (s Store) Routes(ctx context.Context, owner *value.ID) (items []d.ShuttleRoute, err error) {
	err = db.InTenantTx(ctx, s.Pool, "school transport", func(tx db.TenantTx) error {
		var e error
		items, e = db.List(ctx, tx, "read shuttles", latest+`($1::uuid IS NULL OR attendant_id=$1) ORDER BY route_id DESC`, []any{owner}, pgx.RowTo[d.ShuttleRoute])
		return e
	})
	return items, err
}

func (s Store) Family(ctx context.Context) (items []d.ChildJourney, err error) {
	err = db.InTenantTx(ctx, s.Pool, "child journeys", func(tx db.TenantTx) error {
		var e error
		items, e = db.List(ctx, tx, "read family trips", `SELECT journey FROM transport.family_rides()`, nil, pgx.RowTo[d.ChildJourney])
		return e
	})
	return items, err
}

func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "dispatch shuttle", func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "bound dispatch lock", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
			return err
		}
		// Serialize across routes so that a vehicle, adult or pupil cannot leave twice.
		if _, err := tx.Run(ctx, "lock dispatch", `SELECT pg_advisory_xact_lock(hashtextextended('transport:'||tenancy.current_unit()::text,0))`); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
}

func (s session) Retry(ctx context.Context, key string, digest []byte) (d.ShuttleSaved, bool, error) {
	var saved d.ShuttleSaved
	var previous []byte
	err := s.tx.QueryRow(ctx, `SELECT route_id,version,digest FROM transport.shuttle_revision WHERE unit_id=tenancy.current_unit() AND request_key=$1`, key).Scan(&saved.ID, &saved.Version, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, false, nil
	}
	if err != nil {
		return saved, false, db.Doing("find prior dispatch", err)
	}
	if !bytes.Equal(previous, digest) {
		return d.ShuttleSaved{}, false, a.ErrConflict
	}
	return saved, true, nil
}

func (s session) Load(ctx context.Context, id value.ID) (d.ShuttleRoute, error) {
	var r d.ShuttleRoute
	err := s.tx.QueryRow(ctx, `SELECT snapshot FROM transport.shuttle_revision WHERE unit_id=tenancy.current_unit() AND route_id=$1 ORDER BY version DESC LIMIT 1`, id).Scan(&r)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, a.ErrMissing
	}
	return r, db.Doing("load route", err)
}

func (s session) Travelling(ctx context.Context) ([]d.ShuttleRoute, error) {
	return db.List(ctx, s.tx, "find other trips", latest+`snapshot->'trip' IS NOT NULL AND snapshot->'trip'->'finished' IS NULL`, nil, pgx.RowTo[d.ShuttleRoute])
}

func (s session) Consent(ctx context.Context, ids []value.ID) error {
	permitted, err := s.Privacy.CheckChildrenProcessing(ctx, s.tx, ids, "school_transport")
	if err != nil {
		return db.Doing("confirm transport consent", err)
	}
	for _, id := range ids {
		if !permitted[id] {
			return a.ErrStudent
		}
	}
	return nil
}

func (s session) Record(ctx context.Context, r a.Revision) error {
	route := r.Route
	// The roll describes current state. Preserve the phone observation even when a reset clears it.
	snapshot := struct {
		d.ShuttleRoute
		Mark *d.RiderMark `json:"mark,omitempty"`
	}{route, r.Mark}
	var trip, marked *value.ID
	if r.Mark != nil {
		marked = &r.Mark.StudentID
	}
	if route.Trip != nil {
		trip = &route.Trip.ID
	}
	_, err := s.tx.Run(ctx, "save trip revision", `INSERT INTO transport.shuttle_revision
 (route_id,version,attendant_id,actor_id,action,request_key,digest,snapshot,trip_id,marked_id,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, route.ID, route.Version, route.Plan.AttendantID, r.Caller.Account, r.Action, r.Key, r.Digest, snapshot, trip, marked, r.Caller.Now)
	if err != nil {
		return err
	}
	changes, err := audit.NewValues(map[string]any{"version": route.Version})
	if err != nil {
		return db.Doing("prepare trip metadata", err)
	}
	return db.Doing("log trip", s.Trail.Record(ctx, s.tx, audit.Entry{Action: r.Action, TargetType: "transport.shuttle", TargetID: route.ID, Changes: changes}))
}

func Datasets() []export.Dataset {
	return []export.Dataset{{Name: "antar-jemput", Title: "Antar jemput", Tables: []string{"transport.shuttle_revision"}, SQL: `SELECT route_id AS "ID rute",version AS "Versi",action AS "Kegiatan",actor_id AS "ID pencatat",snapshot::text AS "Daftar",created_at AS "Dicatat pada" FROM transport.shuttle_revision WHERE unit_id=tenancy.current_unit() ORDER BY route_id,version`}}
}
