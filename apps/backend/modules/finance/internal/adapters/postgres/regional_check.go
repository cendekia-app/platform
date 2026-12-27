package postgres

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

const checkFields = `id,unit_id,checked_on,review_by,authority,scope,region,outcome,sources,evidence_upload_id,recorded_by,recorded_at`

func scanCheck(row pgx.Row, c *domain.RegionalCheck) error {
	if err := row.Scan(&c.ID, &c.UnitID, &c.CheckedOn, &c.ReviewBy, &c.Authority, &c.Scope, &c.Region, &c.Outcome, &c.Sources, &c.EvidenceUploadID, &c.RecordedBy, &c.RecordedAt); err != nil {
		return fmt.Errorf("scan regional check: %w", err)
	}
	return nil
}

// RegionalClearance evaluates the last decision recorded, even if its check date was earlier.
func (r *SavingsRepository) RegionalClearance(ctx context.Context, unit value.ID, on value.Date) (value.ID, error) {
	if tx := entitlement.ActivationTx(ctx); tx != nil {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock_shared(hashtextextended($1::text,18))", unit.String()); err != nil {
			return value.ID{}, fmt.Errorf("lock activation decision: %w", err)
		}
		return r.clearance(ctx, tx, unit, on)
	}
	if tenancy.IsConsole(ctx) {
		return r.clearance(ctx, r.Console.Or(r.pool), unit, on)
	}
	return r.clearance(ctx, r.pool, unit, on)
}

func (r *SavingsRepository) clearance(ctx context.Context, conn db.Batcher, unit value.ID, on value.Date) (value.ID, error) {
	var c domain.RegionalCheck
	batch := db.InTenantBatch
	predicate := "unit_id=tenancy.current_unit()"
	var args []any
	if scope, ok := tenancy.From(ctx); ok {
		if scope.Unit != unit || !scope.Write {
			return value.ID{}, domain.ErrNotCleared
		}
	} else if tenancy.IsConsole(ctx) {
		batch = db.InConsoleBatch
		predicate = "unit_id=$1"
		args = []any{unit}
	} else {
		return value.ID{}, domain.ErrNotCleared
	}
	region, err := r.jurisdiction(ctx, unit)
	if err != nil {
		return value.ID{}, err
	}
	err = batch(ctx, conn, func(b *pgx.Batch) {
		b.Queue("SELECT "+checkFields+" FROM finance.regional_check WHERE "+predicate+" ORDER BY recorded_at DESC,id DESC LIMIT 1", args...).QueryRow(func(row pgx.Row) error { return scanCheck(row, &c) })
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrNotCleared
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("read regional check: %w", err)
	}
	if c.UnitID != unit || !c.Covers(on, region) || !c.Covers(value.Today(r.clock), region) {
		return value.ID{}, domain.ErrNotCleared
	}
	return c.ID, nil
}

func (r *SavingsRepository) jurisdiction(ctx context.Context, unit value.ID) (string, error) {
	if r.Region == nil {
		return "", domain.ErrNotCleared
	}
	region, err := r.Region(ctx, unit)
	if err != nil {
		slog.WarnContext(ctx, "regional lookup failed", "error_type", fmt.Sprintf("%T", err))
		return "", domain.ErrNotCleared
	}
	return region, nil
}

// RequireClearance holds the decision lock through posting.
func (r *SavingsRepository) RequireClearance(ctx context.Context, tx pgx.Tx, on value.Date) error {
	return r.clearedBatch(ctx, tx, on, nil)
}

// The legacy batch is one implicit transaction. A server-side refusal aborts
// queued writes too, before the client receives any row callbacks.
func (r *SavingsRepository) clearedBatch(ctx context.Context, conn db.Batcher, on value.Date, write func(*pgx.Batch)) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return domain.ErrNotCleared
	}
	region, err := r.jurisdiction(ctx, scope.Unit)
	if err != nil {
		return err
	}
	err = db.InTenantBatch(ctx, conn, func(b *pgx.Batch) {
		b.Queue("SELECT pg_advisory_xact_lock_shared(hashtextextended(tenancy.current_unit()::text,18))")
		b.Queue("SELECT finance.require_clearance($1,$2,$3)", region, on, value.Today(r.clock))
		if write != nil {
			write(b)
		}
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "P1801" {
		return domain.ErrNotCleared
	}
	return err
}

func (r *SavingsRepository) claimEvidence(ctx context.Context, tx pgx.Tx, c domain.RegionalCheck) error {
	if c.EvidenceUploadID != nil {
		if r.Documents == nil {
			return domain.ErrUnavailable
		}
		if _, err := r.Documents.ClaimUpload(ctx, tx, &c.UnitID, *c.EvidenceUploadID, "finance.regional_check"); err != nil {
			return fmt.Errorf("claim evidence: %w", err)
		}
	}
	return nil
}

// RecordRegionalCheck appends the evidence, audit and outbox event atomically.
func (r *SavingsRepository) RecordRegionalCheck(ctx context.Context, c domain.RegionalCheck, key string) (domain.RegionalCheck, error) {
	if _, ok := tenancy.From(ctx); ok || !tenancy.IsConsole(ctx) {
		return domain.RegionalCheck{}, domain.ErrForbidden
	}
	if r.Region == nil || r.Audit == nil {
		return domain.RegionalCheck{}, domain.ErrUnavailable
	}
	if _, err := r.Region(ctx, c.UnitID); err != nil {
		return domain.RegionalCheck{}, err
	}
	var saved domain.RegionalCheck
	err := pgx.BeginFunc(ctx, r.Console.Or(r.pool), func(tx pgx.Tx) error {
		if err := db.InConsoleBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue("SELECT pg_advisory_xact_lock(hashtextextended($1::text,18))", c.UnitID.String())
		}); err != nil {
			return err
		}
		err := scanCheck(tx.QueryRow(ctx, "SELECT "+checkFields+" FROM finance.regional_check WHERE unit_id=$1 AND submission_key=$2", c.UnitID, key), &saved)
		if err == nil {
			c.ID, c.RecordedAt = saved.ID, saved.RecordedAt
			if !reflect.DeepEqual(saved, c) {
				return domain.ErrIdempotencyKeyReused
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("check submission: %w", err)
		}
		if err := r.claimEvidence(ctx, tx, c); err != nil {
			return err
		}
		c.ID = value.NewID()
		err = scanCheck(tx.QueryRow(ctx, `INSERT INTO finance.regional_check(id,unit_id,checked_on,review_by,authority,scope,region,outcome,sources,evidence_upload_id,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING `+checkFields, c.ID, c.UnitID, c.CheckedOn, c.ReviewBy, c.Authority, c.Scope, c.Region, c.Outcome, c.Sources, c.EvidenceUploadID, c.RecordedBy, key), &saved)
		if err != nil {
			return fmt.Errorf("insert check: %w", err)
		}
		if err := r.Audit.Record(ctx, tx, audit.Entry{Unit: &c.UnitID, Action: "finance.regional_check.create", TargetType: "finance.regional_check", TargetID: c.ID}); err != nil {
			return fmt.Errorf("audit regional check: %w", err)
		}
		e, err := event.New(domain.RegionalCheckRecorded, c.UnitID, r.clock.Now(), domain.RegionalCheckRecordedV1{SchemaVersion: 1, UnitID: c.UnitID, CheckID: c.ID, CheckedOn: c.CheckedOn, Outcome: c.Outcome})
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, "finance", e)
	})
	if err != nil {
		return domain.RegionalCheck{}, fmt.Errorf("record regional check: %w", err)
	}
	return saved, nil
}

// RegionalChecks pages the unit's immutable history by check date and ID.
func (r *SavingsRepository) RegionalChecks(ctx context.Context, unit value.ID, limit int32, cursor string) ([]domain.RegionalCheck, string, error) {
	if _, ok := tenancy.From(ctx); ok || !tenancy.IsConsole(ctx) {
		return nil, "", domain.ErrForbidden
	}
	if r.Region == nil {
		return nil, "", domain.ErrUnavailable
	}
	if _, err := r.Region(ctx, unit); err != nil {
		return nil, "", err
	}
	if limit < 1 || limit > 200 {
		return nil, "", domain.ErrCursor
	}
	var day, id any
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		date, key, ok := strings.Cut(string(raw), "/")
		on, dateErr := value.ParseDate(date)
		after, idErr := value.ParseID(key)
		if err != nil || !ok || dateErr != nil || idErr != nil {
			return nil, "", domain.ErrCursor
		}
		day, id = on, after
	}
	var out []domain.RegionalCheck
	err := db.InConsoleBatch(ctx, r.Console.Or(r.pool), func(b *pgx.Batch) {
		b.Queue("SELECT "+checkFields+` FROM finance.regional_check WHERE unit_id=$1 AND ($2::date IS NULL OR (checked_on,id)<($2,$3))
 ORDER BY checked_on DESC,id DESC LIMIT $4`, unit, day, id, limit+1).Query(func(rows pgx.Rows) error {
			var err error
			out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.RegionalCheck])
			if err != nil {
				return fmt.Errorf("scan regional checks: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, "", fmt.Errorf("list regional checks: %w", err)
	}
	if len(out) <= int(limit) {
		return out, "", nil
	}
	last := out[limit-1]
	return out[:limit], base64.RawURLEncoding.EncodeToString([]byte(last.CheckedOn.String() + "/" + last.ID.String())), nil
}
