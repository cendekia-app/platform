package postgres

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

const deviceFields = "id,unit_id,label,kind,cloud_id,version,created_at,expires_at,last_contact,revoked_at"

func readPolicy(ctx context.Context, tx db.TenantTx) (p d.GatePolicy, err error) {
	err = tx.QueryRow(ctx, `SELECT late_after,share_with_family,version FROM attendance.gate_policy WHERE unit_id=`+db.ReadableUnit).Scan(&p.Late, &p.Share, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, db.Doing("read gate policy", err)
}

func (s Store) Desk(ctx context.Context) (out []d.Device, p d.GatePolicy, err error) {
	err = db.InTenantTx(ctx, s.Pool, "open gate", func(tx db.TenantTx) error {
		out, err = db.List(ctx, tx, "list readers", "SELECT "+deviceFields+" FROM attendance.gate_device WHERE unit_id="+db.ReadableUnit+" ORDER BY revoked_at IS NOT NULL,created_at DESC,id LIMIT 200", nil, pgx.RowToStructByPos[d.Device])
		if err != nil {
			return err
		}
		p, err = readPolicy(ctx, tx)
		return err
	})
	return out, p, err
}

func (s Store) gateAudit(ctx context.Context, tx db.TenantTx, action, kind string, id value.ID) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	return s.Audit.Record(ctx, tx.Tx, audit.Entry{Action: "attendance.device." + action, TargetType: "attendance." + kind, TargetID: id})
}

func (s Store) AddDevice(ctx context.Context, device d.Device, digest []byte, key string) (d.Device, bool, error) {
	fingerprint := d.Credential(device.Label + "\x00" + device.Kind + "\x00" + device.Cloud + "\x00" + string(digest))
	var replay bool
	err := db.InTenantTx(ctx, s.Pool, "register device", func(tx db.TenantTx) error {
		n, err := tx.Run(ctx, "save reader", `INSERT INTO attendance.gate_device (id,label,kind,cloud_id,created_at,expires_at,digest,submission_key,fingerprint)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING`, device.ID, device.Label, device.Kind, device.Cloud, device.Created, device.Expires, digest, key, fingerprint)
		if err != nil {
			return err
		}
		if n == 1 {
			return s.gateAudit(ctx, tx, "manage", "device", device.ID)
		}
		var prior []byte
		err = tx.QueryRow(ctx, "SELECT "+deviceFields+",fingerprint FROM attendance.gate_device WHERE unit_id=tenancy.current_unit() AND submission_key=$1", key).Scan(&device.ID, &device.Unit, &device.Label, &device.Kind, &device.Cloud, &device.Version, &device.Created, &device.Expires, &device.Last, &device.Revoked, &prior)
		if errors.Is(err, pgx.ErrNoRows) {
			return d.ErrGateConflict
		}
		if err != nil {
			return db.Doing("check saved device", err)
		}
		if !bytes.Equal(prior, fingerprint) {
			return d.ErrReused
		}
		replay = true
		return nil
	})
	return device, replay, err
}

func (s Store) Revoke(ctx context.Context, id value.ID, version int32, now time.Time) (device d.Device, err error) {
	err = db.InTenantTx(ctx, s.Pool, "revoke reader", func(tx db.TenantTx) error {
		err := tx.QueryRow(ctx, `UPDATE attendance.gate_device SET revoked_at=$2,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$3 AND revoked_at IS NULL RETURNING `+deviceFields, id, now, version).Scan(&device.ID, &device.Unit, &device.Label, &device.Kind, &device.Cloud, &device.Version, &device.Created, &device.Expires, &device.Last, &device.Revoked)
		if errors.Is(err, pgx.ErrNoRows) {
			var found bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM attendance.gate_device WHERE unit_id=tenancy.current_unit() AND id=$1)", id).Scan(&found); err != nil {
				return db.Doing("find reader", err)
			}
			if !found {
				return d.ErrGateMissing
			}
			return d.ErrVersion
		}
		if err != nil {
			return db.Doing("update reader", err)
		}
		return s.gateAudit(ctx, tx, "manage", "device", id)
	})
	return device, err
}

func (s Store) SetPolicy(ctx context.Context, p d.GatePolicy) (d.GatePolicy, error) {
	err := db.InTenantTx(ctx, s.Pool, "save gate policy", func(tx db.TenantTx) error {
		var unit value.ID
		q := `UPDATE attendance.gate_policy SET late_after=$1,share_with_family=$2,version=version+1 WHERE version=$3 AND unit_id=tenancy.current_unit() RETURNING unit_id,version`
		if p.Version == 0 {
			q = `INSERT INTO attendance.gate_policy (late_after,share_with_family,version) VALUES ($1,$2,$3::int+1) ON CONFLICT DO NOTHING RETURNING unit_id,version`
		}
		err := tx.QueryRow(ctx, q, p.Late, p.Share, p.Version).Scan(&unit, &p.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return d.ErrVersion
		}
		if err != nil {
			return db.Doing("change policy", err)
		}
		return s.gateAudit(ctx, tx, "manage", "gate_policy", unit)
	})
	return p, err
}

// Authentication runs with no tenant and no grants on policy, taps or secrets.
func (s Store) FindDevice(ctx context.Context, digest []byte) (device d.Device, err error) {
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.gate_digest',$1,true),set_config('role','cendekia_gate',true)`, hex.EncodeToString(digest)); err != nil {
			return db.Doing("limit reader lookup", err)
		}
		err := tx.QueryRow(ctx, "SELECT id,unit_id,kind,cloud_id,expires_at,created_at,version FROM attendance.gate_device").Scan(&device.ID, &device.Unit, &device.Kind, &device.Cloud, &device.Expires, &device.Created, &device.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return d.ErrGateDenied
		}
		return db.Doing("find reader by digest", err)
	})
	return device, db.Doing("identify reader", err)
}

func (s Store) Pair(ctx context.Context, device d.Device, digest []byte, now time.Time) error {
	return db.InTenantTx(ctx, s.Pool, "pair kiosk", func(tx db.TenantTx) error {
		n, err := tx.Run(ctx, "consume gate code", `UPDATE attendance.gate_device SET digest=$2,expires_at=NULL,last_contact=$3,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$4 AND expires_at>$3 AND revoked_at IS NULL`, device.ID, digest, now, device.Version)
		if err != nil {
			return err
		}
		if n != 1 {
			return d.ErrGateDenied
		}
		return s.gateAudit(ctx, tx, "connect", "device", device.ID)
	})
}

func (s Store) RecordTap(ctx context.Context, t d.Tap, digest []byte, key string, now time.Time) (d.Arrival, bool, error) {
	var replay bool
	err := db.InTenantTx(ctx, s.Pool, "record arrival", func(tx db.TenantTx) error {
		// The row lock serialises scans with revocation and checks the current bearer.
		n, err := tx.Run(ctx, "contact reader", `UPDATE attendance.gate_device SET last_contact=greatest(last_contact,$3)
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND digest=$2 AND revoked_at IS NULL AND expires_at IS NULL`, t.Device, digest, now)
		if err != nil {
			return err
		}
		if n != 1 {
			return d.ErrGateDenied
		}
		policy, err := readPolicy(ctx, tx)
		if err != nil {
			return err
		}
		t.Arrival = t.WithCutoff(policy.Late)
		id := value.NewID()
		n, err = tx.Run(ctx, "save arrival", `INSERT INTO attendance.gate_tap (id,device_id,submission_key,card_id,student_id,class_id,school_day,local_time,late,arrived_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,device_id,submission_key) DO NOTHING`, id, t.Device, key, t.Card, t.Student, t.Class, t.Day, t.Local, t.Late, t.At)
		if err != nil {
			return err
		}
		if n == 1 {
			return s.gateAudit(ctx, tx, "connect", "gate_tap", id)
		}
		err = tx.QueryRow(ctx, `SELECT card_id=$3,school_day,local_time,late FROM attendance.gate_tap WHERE unit_id=tenancy.current_unit() AND device_id=$1 AND submission_key=$2`, t.Device, key, t.Card).Scan(&replay, &t.Day, &t.Local, &t.Late)
		if err != nil {
			return db.Doing("check prior arrival", err)
		}
		if !replay {
			return d.ErrReused
		}
		return nil
	})
	return t.Arrival, replay, err
}

func (s Store) Arrivals(ctx context.Context, day value.Date, classes []value.ID) (out []d.Tap, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read gate arrivals", func(tx db.TenantTx) error {
		out, err = db.List(ctx, tx, "earliest arrivals", `SELECT DISTINCT ON (class_id,student_id) class_id,student_id,school_day,local_time,late FROM attendance.gate_tap
 WHERE unit_id=`+db.ReadableUnit+` AND school_day=$1 AND class_id=ANY($2::uuid[]) ORDER BY class_id,student_id,arrived_at,id`, []any{day, classes}, func(row pgx.CollectableRow) (d.Tap, error) {
			var tap d.Tap
			err := row.Scan(&tap.Class, &tap.Student, &tap.Day, &tap.Local, &tap.Late)
			return tap, db.Doing("scan arrival", err)
		})
		return err
	})
	return out, err
}

func (s Store) ChildArrival(ctx context.Context) (out *d.Arrival, err error) {
	err = s.family(ctx, func(tx pgx.Tx) error {
		var a d.Arrival
		err := tx.QueryRow(ctx, "SELECT school_day,local_time,late FROM attendance.family_arrival()").Scan(&a.Day, &a.Local, &a.Late)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return db.Doing("read child arrival", err)
		}
		out = &a
		return nil
	})
	return out, err
}
