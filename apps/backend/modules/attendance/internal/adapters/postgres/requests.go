package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

const requestColumns = `SELECT id,register_id,class_group_id,school_day,semester_id,base_revision,version,kind,reason,basis,status,marks,
 maker_id,maker_staff_id,request_key,fingerprint,decided_by,decide_key,decide_fingerprint,decision_reason,created_at,decided_at
 FROM correction_request WHERE unit_id=tenancy.current_unit() AND `

func scanRequest(row pgx.Row) (d.Request, error) {
	var r d.Request
	var staff, decider *value.ID
	var key, hash, reason *string
	var decidedAt *time.Time
	err := row.Scan(&r.ID, &r.Register, &r.Class, &r.Day, &r.Semester, &r.Base, &r.Version, &r.Kind, &r.Reason, &r.Basis, &r.Status, &r.Marks,
		&r.Maker, &staff, &r.Key, &r.Fingerprint, &decider, &key, &hash, &reason, &r.At, &decidedAt)
	if err != nil {
		return r, err //nolint:wrapcheck // the caller says what it read.
	}
	if staff != nil {
		r.MakerStaff = *staff
	}
	if decider != nil {
		r.DecidedBy, r.DecideKey, r.DecideFingerprint, r.DecisionReason, r.DecidedAt = *decider, *key, *hash, *reason, *decidedAt
	}
	return r, nil
}

func (s session) one(ctx context.Context, where string, args ...any) (*d.Request, error) {
	r, err := scanRequest(s.tx.QueryRow(ctx, requestColumns+where, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read correction request: %w", err)
	}
	return &r, nil
}

// Request reads one request. The roster lock every write takes first keeps two decisions apart.
func (s session) Request(ctx context.Context, id value.ID) (*d.Request, error) {
	return s.one(ctx, `id=$1`, id)
}

func (s session) RequestByKey(ctx context.Context, maker value.ID, key string) (*d.Request, error) {
	return s.one(ctx, `maker_id=$1 AND request_key=$2`, maker, key)
}

func (s session) PendingRequest(ctx context.Context, register value.ID) (*d.Request, error) {
	return s.one(ctx, `register_id=$1 AND status='pending'`, register)
}

func (s session) PendingRegisters(ctx context.Context) (map[value.ID]bool, error) {
	rows, err := s.tx.Query(ctx, `SELECT register_id FROM correction_request WHERE unit_id=tenancy.current_unit() AND status='pending'`)
	if err != nil {
		return nil, fmt.Errorf("read pending requests: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return nil, fmt.Errorf("collect pending requests: %w", err)
	}
	out := make(map[value.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s session) Requests(ctx context.Context, f a.RequestFilter) ([]d.Request, error) {
	var status *string
	if f.Status != "" {
		status = &f.Status
	}
	var maker, cursor *value.ID
	if f.Maker != (value.ID{}) {
		maker = &f.Maker
	}
	if f.Cursor != (value.ID{}) {
		cursor = &f.Cursor
	}
	rows, err := s.tx.Query(ctx, requestColumns+`($1::text IS NULL OR status=$1) AND ($2::uuid IS NULL OR maker_id=$2)
 AND ($3::uuid[] IS NULL OR class_group_id=ANY($3))
 AND ($4::uuid IS NULL OR (created_at,id) < (SELECT c.created_at,c.id FROM correction_request c WHERE c.unit_id=tenancy.current_unit() AND c.id=$4))
 ORDER BY created_at DESC,id DESC LIMIT $5`, status, maker, f.Classes, cursor, f.Limit)
	if err != nil {
		return nil, fmt.Errorf("list correction requests: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Request, error) { return scanRequest(row) })
	if err != nil {
		return nil, fmt.Errorf("collect correction requests: %w", err)
	}
	return out, nil
}

func (s session) CreateRequest(ctx context.Context, r d.Request, actor a.Actor) error {
	var staff *value.ID
	if r.MakerStaff != (value.ID{}) {
		staff = &r.MakerStaff
	}
	var marks []d.Mark
	if r.Kind != d.Void {
		marks = r.Marks
	}
	_, err := s.tx.Exec(ctx, `INSERT INTO correction_request
 (id,register_id,class_group_id,school_day,semester_id,base_revision,kind,reason,basis,marks,maker_id,maker_staff_id,request_key,fingerprint,created_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		r.ID, r.Register, r.Class, r.Day, r.Semester, r.Base, r.Kind, r.Reason, r.Basis, marks, r.Maker, staff, r.Key, r.Fingerprint, r.At)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "correction_request_one_pending" {
		return d.ErrPending
	}
	if err != nil {
		return fmt.Errorf("record correction request: %w", err)
	}
	return s.audit.Record(acting(ctx, actor), s.tx, audit.Entry{
		Action: "attendance.correction_request.create", TargetType: "attendance.register", TargetID: r.Register, Note: r.Kind + " " + r.Reason,
		Changes: []audit.Change{{Field: "marks", Secret: true}},
	})
}

func (s session) DecideRequest(ctx context.Context, r d.Request, actor a.Actor) error {
	_, err := s.tx.Exec(ctx, `UPDATE correction_request SET status=$2,version=$3,decided_by=$4,decided_at=$5,decision_reason=$6,decide_key=$7,decide_fingerprint=$8
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND status='pending'`,
		r.ID, r.Status, r.Version, r.DecidedBy, r.DecidedAt, r.DecisionReason, r.DecideKey, r.DecideFingerprint)
	if err != nil {
		return fmt.Errorf("decide correction request: %w", err)
	}
	return s.audit.Record(acting(ctx, actor), s.tx, audit.Entry{
		Action: "attendance.correction_request.decide", TargetType: "attendance.register", TargetID: r.Register, Note: r.Status + " " + r.DecisionReason,
	})
}
