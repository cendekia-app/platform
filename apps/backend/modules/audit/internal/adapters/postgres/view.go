package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

const (
	entryColumns = `SELECT e.id,e.unit_id,e.seq,e.occurred_at,e.actor_kind,coalesce(e.actor_subject,''),coalesce(e.role,''),%s,
 e.action,e.target_type,e.target_id,e.changes,coalesce(e.note,''),encode(e.hash,'hex') FROM audit.entry e `
	entryFilter = ` AND ($1::timestamptz IS NULL OR e.occurred_at>=$1) AND ($2::timestamptz IS NULL OR e.occurred_at<$2)
 AND ($3='' OR e.actor_subject=$3) AND ($4='' OR e.action=$4) AND ($5='' OR e.target_type=$5)
 AND ($6::uuid IS NULL OR e.target_id=$6)`
)

var (
	// unitEntry is what a school reads of its own chain; consoleEntry leaves out where school staff connected from.
	unitEntry    = fmt.Sprintf(entryColumns, "coalesce(host(e.source_ip),''),coalesce(e.user_agent,'')")
	consoleEntry = fmt.Sprintf(entryColumns, "'',''")
)

// ReadRow is one read to log.
type ReadRow struct {
	Operation, Purpose, TargetType string
	Targets                        []value.ID
	Count                          int32
	Grant                          *value.ID
	Export                         any
}

// LogRead adds a read entry under unit in the caller's transaction. The unit is explicit because a read-only or
// foundation scope has no write unit for the column default; row-level security still bounds it.
func LogRead(ctx context.Context, tx pgx.Tx, who application.Actor, unit value.ID, r ReadRow) error {
	who = who.Clipped()
	var ip any
	if who.IP.IsValid() {
		ip = who.IP.Unmap().String()
	}
	if r.Targets == nil {
		r.Targets = []value.ID{} // nil is SQL NULL, which the column refuses
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit.read_entry(id, unit_id, actor_kind, actor_subject, role, source_ip,
 user_agent, operation, purpose, target_type, target_ids, target_count, support_grant_id, export_details)
 VALUES ($1, $2, $3, $4, NULLIF($5,''), $6::inet, NULLIF($7,''), $8, $9, $10, $11, $12, $13, $14)`,
		value.NewID(), unit, who.Kind, who.Subject, who.Role, ip, who.UserAgent, r.Operation, r.Purpose, r.TargetType,
		r.Targets, r.Count, r.Grant, r.Export); err != nil {
		return fmt.Errorf("insert read entry: %w", err)
	}
	return nil
}

// Viewer reads the trail. Each read and its own log entry share a transaction, so an unlogged read returns nothing.
type Viewer struct {
	Pool    *pgxpool.Pool
	Console *pgxpool.Pool
	Actor   func(context.Context) (application.Actor, error)
}

func (v Viewer) inUnit(ctx context.Context, operation, target string, read func(pgx.Tx, value.ID) ([]value.ID, error)) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return db.ErrNoUnit
	}
	who, err := v.Actor(ctx)
	if err != nil {
		return err
	}
	row := ReadRow{Operation: operation, Purpose: "view", TargetType: target}
	if scope.SupportGrantID != (value.ID{}) {
		row.Purpose, row.Grant = "support", &scope.SupportGrantID
	}
	err = pgx.BeginFunc(ctx, v.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return logged(ctx, tx, who, scope.Unit, row, func() ([]value.ID, error) { return read(tx, scope.Unit) })
	})
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	return nil
}

func logged(ctx context.Context, tx pgx.Tx, who application.Actor, unit value.ID, row ReadRow, read func() ([]value.ID, error)) error {
	targets, err := read()
	if err != nil {
		return err
	}
	row.Targets, row.Count = targets, int32(len(targets)) //nolint:gosec // a page, at most 200
	if err := LogRead(ctx, tx, who, unit, row); err != nil {
		return errors.Join(application.ErrUnlogged, err)
	}
	return nil
}

// shown is the records of rows that reach the page; the store reads one past limit.
func shown[T any](rows []T, limit int32, id func(T) value.ID) []value.ID {
	ids := make([]value.ID, min(len(rows), int(limit)))
	for i := range ids {
		ids[i] = id(rows[i])
	}
	return ids
}

func entryID(e application.Entry) value.ID { return e.ID }

func entries(ctx context.Context, tx pgx.Tx, query string, args ...any) ([]application.Entry, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read audit entries: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[application.Entry])
	if err != nil {
		return nil, fmt.Errorf("read audit entries: %w", err)
	}
	return out, nil
}

func filterArgs(f application.Filter) []any {
	return []any{f.From, f.Until, f.Actor, f.Action, f.TargetType, f.Target}
}

// known refuses a cursor whose record the transaction cannot see.
func known(ctx context.Context, tx pgx.Tx, query string, cursor *value.ID, args ...any) error {
	if cursor == nil {
		return nil
	}
	var found bool
	if err := tx.QueryRow(ctx, query, append([]any{*cursor}, args...)...).Scan(&found); err != nil {
		return fmt.Errorf("read page cursor: %w", err)
	}
	if !found {
		return application.ErrCursor
	}
	return nil
}

const entryInUnit = "SELECT EXISTS(SELECT FROM audit.entry WHERE id=$1 AND unit_id=$2)"

// chain lists one chain by sequence, newest first, one record past the limit.
func chain(ctx context.Context, tx pgx.Tx, columns string, unit value.ID, f application.Filter) ([]application.Entry, error) {
	if err := known(ctx, tx, entryInUnit, f.Cursor, unit); err != nil {
		return nil, err
	}
	return entries(ctx, tx, columns+"WHERE e.unit_id=$7"+entryFilter+`
 AND ($8::uuid IS NULL OR e.seq<(SELECT c.seq FROM audit.entry c WHERE c.id=$8 AND c.unit_id=$7))
 ORDER BY e.seq DESC LIMIT $9`, append(filterArgs(f), unit, f.Cursor, f.Limit+1)...)
}

// Entries lists the scoped unit's chain, newest sequence first.
func (v Viewer) Entries(ctx context.Context, f application.Filter) ([]application.Entry, error) {
	var out []application.Entry
	err := v.inUnit(ctx, "listAuditEntries", "audit.entry", func(tx pgx.Tx, unit value.ID) ([]value.ID, error) {
		var err error
		out, err = chain(ctx, tx, unitEntry, unit, f)
		return shown(out, f.Limit, entryID), err
	})
	return out, err
}

// Entry reads one entry of the scoped unit's chain.
func (v Viewer) Entry(ctx context.Context, id value.ID) (application.Entry, error) {
	var out []application.Entry
	err := v.inUnit(ctx, "getAuditEntry", "audit.entry", func(tx pgx.Tx, unit value.ID) ([]value.ID, error) {
		var err error
		out, err = entries(ctx, tx, unitEntry+"WHERE e.id=$1 AND e.unit_id=$2", id, unit)
		if err == nil && len(out) == 0 {
			err = application.ErrMissing
		}
		return []value.ID{id}, err
	})
	if err != nil {
		return application.Entry{}, err
	}
	return out[0], nil
}

// Reads lists who read sensitive data of the scoped unit, newest first.
func (v Viewer) Reads(ctx context.Context, f application.Filter) ([]application.SensitiveRead, error) {
	var out []application.SensitiveRead
	err := v.inUnit(ctx, "listSensitiveReads", "audit.read_entry", func(tx pgx.Tx, unit value.ID) ([]value.ID, error) {
		if err := known(ctx, tx, "SELECT EXISTS(SELECT FROM audit.read_entry WHERE id=$1 AND unit_id=$2)", f.Cursor, unit); err != nil {
			return nil, err
		}
		rows, err := tx.Query(ctx, `SELECT r.id,r.occurred_at,r.actor_kind,coalesce(r.actor_subject,''),coalesce(r.role,''),coalesce(host(r.source_ip),''),
 r.operation,r.purpose,r.target_type,r.target_count,r.target_ids FROM audit.read_entry r
 WHERE r.unit_id=$1 AND ($2::timestamptz IS NULL OR r.occurred_at>=$2) AND ($3::timestamptz IS NULL OR r.occurred_at<$3)
 AND ($4='' OR r.actor_subject=$4) AND ($5::uuid IS NULL OR $5=ANY(r.target_ids))
 AND ($6::uuid IS NULL OR (r.occurred_at,r.id)<(SELECT c.occurred_at,c.id FROM audit.read_entry c WHERE c.id=$6))
 ORDER BY r.occurred_at DESC,r.id DESC LIMIT $7`, unit, f.From, f.Until, f.Actor, f.Target, f.Cursor, f.Limit+1)
		if err != nil {
			return nil, fmt.Errorf("read sensitive reads: %w", err)
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[application.SensitiveRead])
		if err != nil {
			return nil, fmt.Errorf("read sensitive reads: %w", err)
		}
		return shown(out, f.Limit, func(r application.SensitiveRead) value.ID { return r.ID }), nil
	})
	return out, err
}

// Platform lists one chain by sequence, or every chain by time when unit is nil. The nil UUID is the platform chain.
func (v Viewer) Platform(ctx context.Context, unit *value.ID, f application.Filter) ([]application.Entry, error) {
	who, err := v.Actor(ctx)
	if err != nil {
		return nil, err
	}
	var under value.ID
	if unit != nil {
		under = *unit
	}
	var out []application.Entry
	err = db.InConsoleTx(ctx, v.Console, func(tx pgx.Tx) error {
		row := ReadRow{Operation: "listPlatformAuditEntries", Purpose: "view", TargetType: "audit.entry"}
		return logged(ctx, tx, who, under, row, func() ([]value.ID, error) {
			var err error
			if unit != nil {
				out, err = chain(ctx, tx, consoleEntry, *unit, f)
				return shown(out, f.Limit, entryID), err
			}
			if err = known(ctx, tx, "SELECT EXISTS(SELECT FROM audit.entry WHERE id=$1)", f.Cursor); err != nil {
				return nil, err
			}
			out, err = entries(ctx, tx, consoleEntry+"WHERE true"+entryFilter+`
 AND ($7::uuid IS NULL OR (e.occurred_at,e.id)<(SELECT c.occurred_at,c.id FROM audit.entry c WHERE c.id=$7))
 ORDER BY e.occurred_at DESC,e.id DESC LIMIT $8`, append(filterArgs(f), f.Cursor, f.Limit+1)...)
			return shown(out, f.Limit, entryID), err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list platform audit entries: %w", err)
	}
	return out, nil
}

// Status reads the health of the scoped unit's chain: its size, its last nightly checks and any open break.
func (v Viewer) Status(ctx context.Context) (application.Status, error) {
	var out application.Status
	err := v.inUnit(ctx, "getAuditChainStatus", "audit.entry", func(tx pgx.Tx, unit value.ID) ([]value.ID, error) {
		err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM audit.entry WHERE unit_id=$1),
 (SELECT max(verified_at) FROM audit.verification WHERE unit_id=$1),(SELECT max(day) FROM audit.daily_digest WHERE unit_id=$1)`, unit).
			Scan(&out.Count, &out.Verified, &out.Digest)
		if err != nil {
			return nil, fmt.Errorf("read chain status: %w", err)
		}
		out.Breaks, err = breaks(ctx, tx, "WHERE unit_id=$1 AND resolved_at IS NULL ORDER BY detected_at DESC,id DESC LIMIT 20", unit)
		return nil, err
	})
	return out, err
}

func breaks(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]application.Break, error) {
	rows, err := tx.Query(ctx, "SELECT id,unit_id,kind,seq,day,detected_at,resolved_at IS NOT NULL FROM audit.chain_break "+where, args...)
	if err != nil {
		return nil, fmt.Errorf("read chain breaks: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[application.Break])
	if err != nil {
		return nil, fmt.Errorf("read chain breaks: %w", err)
	}
	return out, nil
}

// Breaks lists the breaks found in every chain, or in one unit's, newest first.
func (v Viewer) Breaks(ctx context.Context, unit *value.ID, resolved *bool, cursor *value.ID, limit int32) ([]application.Break, error) {
	who, err := v.Actor(ctx)
	if err != nil {
		return nil, err
	}
	var under value.ID
	if unit != nil {
		under = *unit
	}
	var out []application.Break
	err = db.InConsoleTx(ctx, v.Console, func(tx pgx.Tx) error {
		row := ReadRow{Operation: "listChainBreaks", Purpose: "view", TargetType: "audit.chain_break"}
		return logged(ctx, tx, who, under, row, func() ([]value.ID, error) {
			if err := known(ctx, tx, "SELECT EXISTS(SELECT FROM audit.chain_break WHERE id=$1)", cursor); err != nil {
				return nil, err
			}
			var err error
			out, err = breaks(ctx, tx, `WHERE ($1::uuid IS NULL OR unit_id=$1) AND ($2::bool IS NULL OR (resolved_at IS NOT NULL)=$2)
 AND ($3::uuid IS NULL OR (detected_at,id)<(SELECT c.detected_at,c.id FROM audit.chain_break c WHERE c.id=$3))
 ORDER BY detected_at DESC,id DESC LIMIT $4`, unit, resolved, cursor, limit+1)
			return shown(out, limit, func(b application.Break) value.ID { return b.ID }), err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list chain breaks: %w", err)
	}
	return out, nil
}
