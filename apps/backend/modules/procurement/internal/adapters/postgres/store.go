// Package postgres keeps immutable procurement revisions in the school's scope.
package postgres

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	a "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

type Store struct {
	Pool    *pgxpool.Pool
	Trail   audit.Service
	Notices notify.Service
}

type session struct {
	tx      db.TenantTx
	trail   audit.Service
	notices notify.Service
}

// shortcut: serialize mutations per school. Split by purchase and item if scans begin to queue.
func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "school procurement", func(tx db.TenantTx) error {
		if write {
			if _, err := tx.Run(ctx, "bound lock wait", `SELECT set_config('lock_timeout','5s',true)`); err != nil {
				return err
			}
			if _, err := tx.Run(ctx, "lock school register", `SELECT pg_advisory_xact_lock(hashtextextended('procurement:'||tenancy.current_unit()::text,0))`); err != nil {
				if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "55P03" {
					return d.ErrBusy
				}
				return err
			}
		}
		return fn(session{tx, s.Trail, s.Notices})
	})
}

func (s session) Retry(ctx context.Context, key string, digest []byte) (d.ProcurementSaved, bool, error) {
	var saved d.ProcurementSaved
	var previous []byte
	err := s.tx.QueryRow(ctx, `SELECT target_id,version,digest FROM procurement.goods_revision WHERE unit_id=tenancy.current_unit() AND request_key=$1 UNION ALL SELECT target_id,version,digest FROM procurement.repair_revision WHERE unit_id=tenancy.current_unit() AND request_key=$1`, key).Scan(&saved.ID, &saved.Version, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, false, nil
	}
	if err != nil {
		return saved, false, db.Doing("find previous revision", err)
	}
	if !bytes.Equal(previous, digest) {
		return d.ProcurementSaved{}, false, d.ErrKey
	}
	return saved, true, nil
}

func (s session) Load(ctx context.Context, kind string, id value.ID) (a.Record, error) {
	if kind == a.Repair {
		return s.job(ctx, id)
	}
	var out a.Record
	err := s.tx.QueryRow(ctx, `SELECT snapshot FROM procurement.goods_revision WHERE unit_id=`+db.ReadableUnit+` AND kind=$1 AND (kind='rules' OR target_id=$2) ORDER BY version DESC LIMIT 1`, kind, id).Scan(&out)
	if errors.Is(err, pgx.ErrNoRows) {
		if kind == a.Rules {
			return out, nil
		}
		return out, d.ErrMissing
	}
	return out, db.Doing("load purchase or inventory record", err)
}

func (s session) Page(ctx context.Context, kind string, cursor, owner *value.ID) ([]a.Record, error) {
	return db.List(ctx, s.tx, "list latest revisions", `SELECT DISTINCT ON(target_id) snapshot FROM procurement.goods_revision
 WHERE unit_id=`+db.ReadableUnit+` AND kind=$1 AND ($2::uuid IS NULL OR target_id<$2) AND ($3::uuid IS NULL OR requester_id=$3)
 ORDER BY target_id DESC,version DESC LIMIT 51`, []any{kind, cursor, owner}, pgx.RowTo[a.Record])
}

func (s session) Allocated(ctx context.Context, id value.ID, line int32) (int64, error) {
	var n int64
	err := s.tx.QueryRow(ctx, `SELECT coalesce(sum(allocated),0) FROM procurement.goods_revision
 WHERE unit_id=tenancy.current_unit() AND purchase_id=$1 AND line=$2`, id, line).Scan(&n)
	return n, db.Doing("count registered pieces", err)
}

func (s session) Append(ctx context.Context, r a.Revision) error {
	if r.Job != nil {
		return s.appendJob(ctx, r)
	}
	var estimate, awarded, charged *value.Rupiah
	var requester, purchase *value.ID
	var line, quantity *int32
	var code, receipt string
	var policy d.PurchaseRules
	if r.Rules != nil {
		policy = *r.Rules
	}
	if p := r.Purchase; p != nil {
		requester = &p.Maker.Staff
		estimate = &p.Total
		policy = p.Policy
		if p.Order != nil {
			awarded = &p.Order.Quotes[0].Amount
		}
		if p.Invoice != nil {
			charged = &p.Invoice.Amount
		}
		if r.Action == a.RecordPurchasePayment {
			receipt = p.ReceiptClaim()
		}
	}
	if r.Goods != nil && r.Version == 1 {
		g := r.Goods.Registration
		code = g.Code
		if g.PurchaseID != nil {
			purchase, line, quantity = g.PurchaseID, g.Line, &g.Quantity
		}
	}
	_, err := s.tx.Run(ctx, "store procurement revision", `INSERT INTO procurement.goods_revision
 (target_id,version,kind,action,account_id,staff_id,request_key,digest,requester_id,estimate,awarded,charged,foundation_above,compare_above,code,evidence,purchase_id,line,allocated,snapshot,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,NULLIF($15,''),NULLIF($16,''),$17,$18,$19,$20,$21)`,
		r.ID, r.Version, r.Kind, r.Action, r.By.Account, r.By.Staff, r.Key, r.Digest, requester, estimate, awarded, charged, policy.FoundationAbove, policy.CompareAbove, code, receipt, purchase, line, quantity, r.Record, r.By.At)
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pg.ConstraintName {
		case "goods_revision_code":
			return d.ErrCode
		case "goods_revision_payment":
			return d.ErrEvidence
		}
	}
	return err
}

func (s session) Audit(ctx context.Context, action, kind string, record d.ProcurementSaved) error {
	changes, err := audit.NewValues(map[string]any{"version": record.Version})
	if err != nil {
		return db.Doing("prepare audit metadata", err)
	}
	return db.Doing("log procurement change", s.trail.Record(ctx, s.tx, audit.Entry{Action: action, TargetType: "procurement." + kind, TargetID: record.ID, Changes: changes}))
}

func Datasets() []export.Dataset {
	return []export.Dataset{{Name: "pengadaan-barang", Title: "Pengadaan dan inventaris", Tables: []string{"procurement.goods_revision"},
		SQL: `SELECT target_id AS "ID",version AS "Versi",kind AS "Jenis",action AS "Kegiatan",staff_id AS "ID petugas",estimate AS "Perkiraan",awarded AS "Harga pesanan",charged AS "Tagihan",snapshot::text AS "Catatan",created_at AS "Dicatat pada" FROM procurement.goods_revision WHERE unit_id=tenancy.current_unit() ORDER BY target_id,version`},
		{Name: "perbaikan", Title: "Perbaikan dan perawatan", Tables: []string{"procurement.repair_revision"},
			SQL: `SELECT target_id AS "ID",version AS "Versi",action AS "Kegiatan",staff_id AS "ID petugas",snapshot::text AS "Catatan",encode(photo,'base64') AS "Foto JPG (base64)",created_at AS "Dicatat pada" FROM procurement.repair_revision WHERE unit_id=tenancy.current_unit() ORDER BY target_id,version`}}
}
