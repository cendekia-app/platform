package flag

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrNotFound means no flag value row matches the ID.
	ErrNotFound = errors.New("flag: value not found")
	// ErrValueExists means a value for the same key and unit (or global) already exists.
	ErrValueExists = errors.New("flag: value already exists")
	// ErrAlreadyRemoved means the value row was already deleted.
	ErrAlreadyRemoved = errors.New("flag: value already removed")
	// ErrInvalidCursor means the pagination cursor could not be decoded.
	ErrInvalidCursor = errors.New("flag: invalid cursor")
)

// VersionConflictError reports a stale If-Match version on a flag value update.
type VersionConflictError struct {
	CurrentVersion int32
}

func (e VersionConflictError) Error() string {
	return fmt.Sprintf("flag: version conflict, current version %d", e.CurrentVersion)
}

// ValueRow is one row in flag.feature_flags.
type ValueRow struct {
	ID        value.ID
	Key       string
	UnitID    *value.ID
	Enabled   bool
	Version   int32
	UpdatedAt time.Time
	UpdatedBy string
}

// ChangeRow is one row in flag.feature_flag_change.
type ChangeRow struct {
	ID         value.ID
	Key        string
	UnitID     *value.ID
	OldEnabled *bool
	NewEnabled *bool
	Actor      string
	Reason     string
	ChangedAt  time.Time
}

// ValueFilter filters flag value listings.
type ValueFilter struct {
	Key    string
	UnitID *value.ID
	Scope  string // "", "global", or "unit"
}

// ChangeFilter filters flag change history listings.
type ChangeFilter struct {
	Key    string
	UnitID *value.ID
}

// Admin executes audited console writes and reads on flag tables inside the
// caller's console transaction, so history rows and audit entries commit atomically.
type Admin struct{}

func NewAdmin() Admin { return Admin{} }

func setAuditSettings(ctx context.Context, tx pgx.Tx, actor, reason string) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('flag.actor', $1, true), set_config('flag.reason', $2, true)`, actor, reason); err != nil {
		return fmt.Errorf("flag: set audit context: %w", err)
	}
	return nil
}

// GlobalValues returns every global row (unit_id IS NULL) keyed by flag key.
func (Admin) GlobalValues(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, `SELECT key, enabled FROM flag.feature_flags WHERE unit_id IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("flag: list global values: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var key string
		var enabled bool
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, fmt.Errorf("flag: scan global value: %w", err)
		}
		out[key] = enabled
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("flag: iterate global values: %w", err)
	}
	return out, nil
}

type valueCursor struct {
	Key    string   `json:"k"`
	UnitID string   `json:"u"`
	ID     value.ID `json:"i"`
}

func encodeValueCursor(r ValueRow) string {
	unit := ""
	if r.UnitID != nil {
		unit = r.UnitID.String()
	}
	raw, _ := json.Marshal(valueCursor{Key: r.Key, UnitID: unit, ID: r.ID}) //nolint:errchkjson // primitive fields
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeValueCursor(raw string) (valueCursor, error) {
	var c valueCursor
	if raw == "" {
		return c, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, ErrInvalidCursor
	}
	if err := json.Unmarshal(b, &c); err != nil || c.Key == "" || c.ID == (value.ID{}) {
		return c, ErrInvalidCursor
	}
	if c.UnitID != "" {
		if _, err := value.ParseID(c.UnitID); err != nil {
			return c, ErrInvalidCursor
		}
	}
	return c, nil
}

// ListValues lists flag values ordered by key, unit_id NULLS FIRST, id.
func (Admin) ListValues(ctx context.Context, tx pgx.Tx, f ValueFilter, cursor string, limit int) ([]ValueRow, string, error) {
	c, err := decodeValueCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	var afterUnit any
	if c.UnitID != "" {
		afterUnit, err = value.ParseID(c.UnitID)
		if err != nil {
			return nil, "", ErrInvalidCursor
		}
	}
	rows, err := tx.Query(ctx, `
		SELECT id, key, unit_id, enabled, version, updated_at, updated_by
		FROM flag.feature_flags
		WHERE ($1::text = '' OR key = $1)
		  AND ($2::uuid IS NULL OR unit_id = $2)
		  AND ($3::text = '' OR ($3 = 'global' AND unit_id IS NULL) OR ($3 = 'unit' AND unit_id IS NOT NULL))
		  AND ($4::text = '' OR (
		      key > $4
		      OR (key = $4 AND (
		          ($5::uuid IS NULL AND unit_id IS NOT NULL)
		          OR ($5::uuid IS NULL AND unit_id IS NULL AND id > $6::uuid)
		          OR ($5::uuid IS NOT NULL AND unit_id IS NOT NULL AND (unit_id, id) > ($5::uuid, $6::uuid))
		      ))
		  ))
		ORDER BY key ASC, unit_id ASC NULLS FIRST, id ASC
		LIMIT $7`,
		f.Key, f.UnitID, f.Scope, c.Key, afterUnit, c.ID, limit+1)
	if err != nil {
		return nil, "", fmt.Errorf("flag: list values: %w", err)
	}
	defer rows.Close()
	out := make([]ValueRow, 0, limit)
	var next string
	for rows.Next() {
		if len(out) == limit {
			next = encodeValueCursor(out[limit-1])
			break
		}
		var r ValueRow
		if err := rows.Scan(&r.ID, &r.Key, &r.UnitID, &r.Enabled, &r.Version, &r.UpdatedAt, &r.UpdatedBy); err != nil {
			return nil, "", fmt.Errorf("flag: scan value: %w", err)
		}
		r.UpdatedAt = r.UpdatedAt.UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("flag: iterate values: %w", err)
	}
	return out, next, nil
}

// Create inserts a new global or unit flag value and sets the trigger's actor/reason context.
func (Admin) Create(ctx context.Context, tx pgx.Tx, key string, unit *value.ID, enabled bool, actor, reason string) (ValueRow, error) {
	if err := setAuditSettings(ctx, tx, actor, reason); err != nil {
		return ValueRow{}, err
	}
	id := value.NewID()
	var r ValueRow
	err := tx.QueryRow(ctx, `
		INSERT INTO flag.feature_flags (id, key, unit_id, enabled, version, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, 1, $5, now())
		RETURNING id, key, unit_id, enabled, version, updated_at, updated_by`,
		id, key, unit, enabled, actor).
		Scan(&r.ID, &r.Key, &r.UnitID, &r.Enabled, &r.Version, &r.UpdatedAt, &r.UpdatedBy)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return ValueRow{}, ErrValueExists
		}
		return ValueRow{}, fmt.Errorf("flag: create value: %w", err)
	}
	r.UpdatedAt = r.UpdatedAt.UTC()
	return r, nil
}

// Update changes an existing flag value with optimistic locking and sets the trigger's actor/reason context.
// It returns (previous, updated, nil).
func (Admin) Update(ctx context.Context, tx pgx.Tx, id value.ID, expectedVersion int32, enabled bool, actor, reason string) (ValueRow, ValueRow, error) {
	var cur ValueRow
	err := tx.QueryRow(ctx, `
		SELECT id, key, unit_id, enabled, version, updated_at, updated_by
		FROM flag.feature_flags WHERE id = $1 FOR UPDATE`, id).
		Scan(&cur.ID, &cur.Key, &cur.UnitID, &cur.Enabled, &cur.Version, &cur.UpdatedAt, &cur.UpdatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return ValueRow{}, ValueRow{}, ErrNotFound
	}
	if err != nil {
		return ValueRow{}, ValueRow{}, fmt.Errorf("flag: lock value: %w", err)
	}
	if cur.Version != expectedVersion {
		return ValueRow{}, ValueRow{}, VersionConflictError{CurrentVersion: cur.Version}
	}
	if err := setAuditSettings(ctx, tx, actor, reason); err != nil {
		return ValueRow{}, ValueRow{}, err
	}
	var next ValueRow
	err = tx.QueryRow(ctx, `
		UPDATE flag.feature_flags
		SET enabled = $2, version = version + 1, updated_by = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, key, unit_id, enabled, version, updated_at, updated_by`,
		id, enabled, actor).
		Scan(&next.ID, &next.Key, &next.UnitID, &next.Enabled, &next.Version, &next.UpdatedAt, &next.UpdatedBy)
	if err != nil {
		return ValueRow{}, ValueRow{}, fmt.Errorf("flag: update value: %w", err)
	}
	cur.UpdatedAt = cur.UpdatedAt.UTC()
	next.UpdatedAt = next.UpdatedAt.UTC()
	return cur, next, nil
}

// Remove deletes a flag value row and returns the change row recorded by the history trigger.
// An already-removed ID returns ErrAlreadyRemoved, an unknown one ErrNotFound.
func (Admin) Remove(ctx context.Context, tx pgx.Tx, id value.ID, actor, reason string) (ChangeRow, error) {
	if err := setAuditSettings(ctx, tx, actor, reason); err != nil {
		return ChangeRow{}, err
	}
	var key string
	err := tx.QueryRow(ctx, `DELETE FROM flag.feature_flags WHERE id = $1 RETURNING key`, id).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		var existed bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM flag.feature_flag_change WHERE value_id = $1)`, id).Scan(&existed); err != nil {
			return ChangeRow{}, fmt.Errorf("flag: read removed value: %w", err)
		}
		if existed {
			return ChangeRow{}, ErrAlreadyRemoved
		}
		return ChangeRow{}, ErrNotFound
	}
	if err != nil {
		return ChangeRow{}, fmt.Errorf("flag: remove value: %w", err)
	}
	var c ChangeRow
	err = tx.QueryRow(ctx, `
		SELECT id, key, unit_id, old_enabled, new_enabled, actor, reason, changed_at
		FROM flag.feature_flag_change
		WHERE value_id = $1 AND new_enabled IS NULL`, id).
		Scan(&c.ID, &c.Key, &c.UnitID, &c.OldEnabled, &c.NewEnabled, &c.Actor, &c.Reason, &c.ChangedAt)
	if err != nil {
		return ChangeRow{}, fmt.Errorf("flag: read remove change: %w", err)
	}
	c.ChangedAt = c.ChangedAt.UTC()
	return c, nil
}

type changeCursor struct {
	At time.Time `json:"t"`
	ID value.ID  `json:"i"`
}

func encodeChangeCursor(r ChangeRow) string {
	raw, _ := json.Marshal(changeCursor{At: r.ChangedAt.UTC(), ID: r.ID}) //nolint:errchkjson // timestamp and UUID
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeChangeCursor(raw string) (changeCursor, error) {
	var c changeCursor
	if raw == "" {
		return c, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, ErrInvalidCursor
	}
	if err := json.Unmarshal(b, &c); err != nil || c.At.IsZero() || c.ID == (value.ID{}) {
		return c, ErrInvalidCursor
	}
	return c, nil
}

// Changes returns flag history rows newest first, ordered by (changed_at DESC, id DESC).
func (Admin) Changes(ctx context.Context, tx pgx.Tx, f ChangeFilter, cursor string, limit int) ([]ChangeRow, string, error) {
	c, err := decodeChangeCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	var afterAt any
	if !c.At.IsZero() {
		afterAt = c.At
	}
	rows, err := tx.Query(ctx, `
		SELECT id, key, unit_id, old_enabled, new_enabled, actor, reason, changed_at
		FROM flag.feature_flag_change
		WHERE ($1::text = '' OR key = $1)
		  AND ($2::uuid IS NULL OR unit_id = $2)
		  AND ($3::timestamptz IS NULL OR (changed_at, id) < ($3, $4::uuid))
		ORDER BY changed_at DESC, id DESC
		LIMIT $5`,
		f.Key, f.UnitID, afterAt, c.ID, limit+1)
	if err != nil {
		return nil, "", fmt.Errorf("flag: list changes: %w", err)
	}
	defer rows.Close()
	out := make([]ChangeRow, 0, limit)
	var next string
	for rows.Next() {
		if len(out) == limit {
			next = encodeChangeCursor(out[limit-1])
			break
		}
		var r ChangeRow
		if err := rows.Scan(&r.ID, &r.Key, &r.UnitID, &r.OldEnabled, &r.NewEnabled, &r.Actor, &r.Reason, &r.ChangedAt); err != nil {
			return nil, "", fmt.Errorf("flag: scan change: %w", err)
		}
		r.ChangedAt = r.ChangedAt.UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("flag: iterate changes: %w", err)
	}
	return out, next, nil
}
