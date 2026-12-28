package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// FieldRecorder audits a change of a field in the transaction that stores it. before is nil for a new field.
type FieldRecorder func(ctx context.Context, tx pgx.Tx, permission string, before *domain.CustomField, after domain.CustomField) error

// CustomFields stores the fields a unit added to its records.
type CustomFields struct {
	pool   *pgxpool.Pool
	record FieldRecorder
}

// NewCustomFields returns the store. Without a recorder every write is refused.
func NewCustomFields(pool *pgxpool.Pool, record FieldRecorder) *CustomFields {
	return &CustomFields{pool: pool, record: record}
}

const fieldColumns = `id, entity, key, label, coalesce(description, ''), type, required, max_length, options, position, active, version`

func scanField(row pgx.CollectableRow) (domain.CustomField, error) {
	var f domain.CustomField
	if err := row.Scan(&f.ID, &f.Entity, &f.Key, &f.Label, &f.Description, &f.Type, &f.Required, &f.MaxLength, &f.Options, &f.Position, &f.Active, &f.Version); err != nil {
		return f, fmt.Errorf("scan custom field: %w", err)
	}
	return f, nil
}

func (s *CustomFields) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	if _, ok := tenancyUnit(ctx); !ok {
		return db.ErrNoUnit
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return fmt.Errorf("scope: %w", err)
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("custom fields: %w", err)
	}
	return nil
}

// List returns the fields of one kind of record in the order of the form.
func (s *CustomFields) List(ctx context.Context, f application.FieldFilter) (out []domain.CustomField, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+fieldColumns+` FROM setting.custom_field
			WHERE unit_id = tenancy.current_unit() AND entity = $1 AND ($2::boolean IS NULL OR active = $2) AND (position, id) > ($3, $4)
			ORDER BY position, id LIMIT $5`, f.Entity, f.Active, f.AfterPosition, f.AfterID, f.Limit)
		if err != nil {
			return fmt.Errorf("list: %w", err)
		}
		if out, err = pgx.CollectRows(rows, scanField); err != nil {
			return fmt.Errorf("read: %w", err)
		}
		return nil
	})
	return out, err
}

// Create adds a field, or returns the one first stored for the same submission.
func (s *CustomFields) Create(ctx context.Context, f domain.CustomField, sub application.Submission) (domain.CustomField, bool, error) {
	if s.record == nil {
		return f, false, domain.ErrAuditUnavailable
	}
	replayed := false
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockKey(ctx, tx, "idempotency:"+sub.Key); err != nil {
			return err
		}
		var err error
		if replayed, err = replayField(ctx, tx, sub, &f); err != nil || replayed {
			return err
		}
		// Two operators adding the 30th field queue here.
		if err := lockKey(ctx, tx, "custom_field:"+f.Entity); err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM setting.custom_field WHERE unit_id = tenancy.current_unit() AND entity = $1 AND active`, f.Entity).Scan(&active); err != nil {
			return fmt.Errorf("count: %w", err)
		}
		if active >= domain.MaxActiveFields {
			return domain.ErrFieldLimit
		}
		_, err = tx.Exec(ctx, `INSERT INTO setting.custom_field (id, entity, key, label, description, type, required, max_length, options, position)
			VALUES ($1, $2, $3, $4, nullif($5, ''), $6, $7, $8, $9, $10)`, f.ID, f.Entity, f.Key, f.Label, f.Description, f.Type, f.Required, f.MaxLength, optionsArg(f.Options), f.Position)
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return domain.ErrFieldKeyTaken
		}
		if err != nil {
			return fmt.Errorf("insert: %w", err)
		}
		raw, err := json.Marshal(f)
		if err != nil {
			return fmt.Errorf("encode response: %w", err)
		}
		if _, err := tx.Exec(ctx, storeSubmissionSQL, sub.Key, sub.Digest[:], raw); err != nil {
			return fmt.Errorf("store submission: %w", err)
		}
		return s.record(ctx, tx, "setting.custom_field.create", nil, f)
	})
	return f, replayed, err
}

func optionsArg(o []domain.FieldOption) any {
	if len(o) == 0 {
		return nil
	}
	return o
}

func replayField(ctx context.Context, tx pgx.Tx, sub application.Submission, out *domain.CustomField) (bool, error) {
	var hash, raw []byte
	err := tx.QueryRow(ctx, submissionSQL, sub.Key).Scan(&hash, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("load submission: %w", err)
	}
	if !bytes.Equal(hash, sub.Digest[:]) {
		return false, domain.ErrKeyReused
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return false, fmt.Errorf("decode response: %w", err)
	}
	return true, nil
}

// Change locks a field, applies change and stores the result. version is nil where the operation names none.
func (s *CustomFields) Change(ctx context.Context, id value.ID, version *int32, change func(domain.CustomField) (domain.CustomField, error)) (out domain.CustomField, err error) {
	if s.record == nil {
		return out, domain.ErrAuditUnavailable
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+fieldColumns+` FROM setting.custom_field WHERE unit_id = tenancy.current_unit() AND id = $1 FOR UPDATE`, id)
		if err != nil {
			return fmt.Errorf("lock: %w", err)
		}
		before, err := pgx.CollectExactlyOneRow(rows, scanField)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrFieldNotFound
		}
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		if version != nil && *version != before.Version {
			return domain.ErrStaleVersion
		}
		if out, err = change(before); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE setting.custom_field SET label=$2, description=nullif($3,''), required=$4, options=$5, position=$6, active=$7, version=$8
			WHERE unit_id = tenancy.current_unit() AND id=$1`, id, out.Label, out.Description, out.Required, optionsArg(out.Options), out.Position, out.Active, out.Version); err != nil {
			return fmt.Errorf("update: %w", err)
		}
		return s.record(ctx, tx, "setting.custom_field.update", &before, out)
	})
	return out, err
}
