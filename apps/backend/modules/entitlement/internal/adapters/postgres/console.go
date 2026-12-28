package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// ConsoleStore serves console operations over db.ConsolePool with console RLS scope.
// All SQL schema-qualifies entitlement.* because the console pool's search_path is public.
type ConsoleStore struct {
	Console db.ConsolePool
	Targets org.ConsoleTargets
	Units   org.ConsoleUnits
	Audit   audit.Service
	Flags   flag.Admin
}

var _ application.ConsoleRepo = (*ConsoleStore)(nil)

func (s *ConsoleStore) require() error {
	if s.Console.Pool == nil {
		return domain.ErrUnavailable
	}
	return nil
}

func lock(ctx context.Context, tx pgx.Tx, key string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key); err != nil {
		return fmt.Errorf("entitlement lock %s: %w", key, err)
	}
	return nil
}

func replay(ctx context.Context, tx pgx.Tx, subject value.ID, key, op string, req any, now time.Time, out any) (bool, [32]byte, error) {
	raw, err := json.Marshal(struct {
		Op  string `json:"op"`
		Req any    `json:"req"`
	}{Op: op, Req: req})
	if err != nil {
		return false, [32]byte{}, fmt.Errorf("encode idempotency request: %w", err)
	}
	sum := sha256.Sum256(raw)
	if err := lock(ctx, tx, "entitlement:idem:"+subject.String()+":"+key); err != nil {
		return false, sum, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM entitlement.idempotency WHERE subject=$1 AND key=$2 AND created_at <= $3::timestamptz - interval '7 days'`, subject, key, now); err != nil {
		return false, sum, fmt.Errorf("expire idempotency key: %w", err)
	}
	var oldHash, body []byte
	err = tx.QueryRow(ctx, `SELECT request_hash, response FROM entitlement.idempotency WHERE subject=$1 AND key=$2`, subject, key).Scan(&oldHash, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, sum, nil
	}
	if err != nil {
		return false, sum, fmt.Errorf("read idempotency key: %w", err)
	}
	if !bytes.Equal(oldHash, sum[:]) {
		return false, sum, domain.ErrIdempotencyKeyReused
	}
	if err := json.Unmarshal(body, out); err != nil {
		return false, sum, fmt.Errorf("decode idempotency response: %w", err)
	}
	return true, sum, nil
}

func remember(ctx context.Context, tx pgx.Tx, subject value.ID, key string, hash [32]byte, resp any, now time.Time) error {
	body, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("encode idempotency response: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO entitlement.idempotency (subject, key, request_hash, response, created_at) VALUES ($1,$2,$3,$4,$5)`, subject, key, hash[:], body, now); err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	return nil
}

func auditChange(field string, oldVal, newVal any) (audit.Change, error) {
	c := audit.Change{Field: field}
	if oldVal != nil {
		b, err := json.Marshal(oldVal)
		if err != nil {
			return c, fmt.Errorf("marshal audit old %s: %w", field, err)
		}
		c.Old = b
	}
	if newVal != nil {
		b, err := json.Marshal(newVal)
		if err != nil {
			return c, fmt.Errorf("marshal audit new %s: %w", field, err)
		}
		c.New = b
	}
	return c, nil
}

func (s *ConsoleStore) recordAudit(ctx context.Context, tx pgx.Tx, unit *value.ID, action, targetType string, targetID value.ID, changes []audit.Change, note string) error {
	if s.Audit == nil {
		return domain.ErrUnavailable
	}
	return s.Audit.Record(ctx, tx, audit.Entry{
		Unit:       unit,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Changes:    changes,
		Note:       note,
	})
}

const agreementCols = `id, foundation_id, reference, plan_code, student_quota, starts_on, ends_on, note, version, created_by, created_at, updated_at`

func scanAgreement(row pgx.Row) (domain.Agreement, error) {
	var a domain.Agreement
	err := row.Scan(&a.ID, &a.FoundationID, &a.Reference, &a.PlanCode, &a.StudentQuota, &a.StartsOn, &a.EndsOn, &a.Note, &a.Version, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Agreement{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Agreement{}, fmt.Errorf("scan agreement: %w", err)
	}
	a.CreatedAt = a.CreatedAt.UTC()
	a.UpdatedAt = a.UpdatedAt.UTC()
	return a, nil
}

type agreementCursor struct {
	StartsOn string   `json:"s"`
	ID       value.ID `json:"i"`
}

func encodeAgreementCursor(a domain.Agreement) string {
	raw, _ := json.Marshal(agreementCursor{StartsOn: a.StartsOn.String(), ID: a.ID}) //nolint:errchkjson // string and UUID
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeAgreementCursor(raw string) (value.Date, value.ID, error) {
	if raw == "" {
		return value.Date{}, value.ID{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return value.Date{}, value.ID{}, domain.ErrInvalidCursor
	}
	var c agreementCursor
	if err := json.Unmarshal(b, &c); err != nil || c.ID == (value.ID{}) {
		return value.Date{}, value.ID{}, domain.ErrInvalidCursor
	}
	d, err := value.ParseDate(c.StartsOn)
	if err != nil {
		return value.Date{}, value.ID{}, domain.ErrInvalidCursor
	}
	return d, c.ID, nil
}

func (s *ConsoleStore) ListAgreements(ctx context.Context, f application.AgreementFilter) ([]domain.Agreement, string, error) {
	if err := s.require(); err != nil {
		return nil, "", err
	}
	afterDate, afterID, err := decodeAgreementCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	var afterDateArg any
	if !afterDate.IsZero() {
		afterDateArg = afterDate
	}
	items := make([]domain.Agreement, 0, f.Limit)
	var next string
	err = db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT `+agreementCols+`
			FROM entitlement.agreement
			WHERE ($1::uuid IS NULL OR foundation_id = $1::uuid)
			  AND ($2::date IS NULL OR $2::date BETWEEN starts_on AND ends_on)
			  AND ($3::date IS NULL OR starts_on < $3::date OR (starts_on = $3::date AND id > $4::uuid))
			ORDER BY starts_on DESC, id ASC
			LIMIT $5`,
			f.FoundationID, f.ActiveOn, afterDateArg, afterID, f.Limit+1)
		if err != nil {
			return fmt.Errorf("list agreements: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(items) == f.Limit {
				next = encodeAgreementCursor(items[f.Limit-1])
				break
			}
			a, err := scanAgreement(rows)
			if err != nil {
				return err
			}
			items = append(items, a)
		}
		return rows.Err()
	})
	return items, next, err
}

func (s *ConsoleStore) GetAgreement(ctx context.Context, id value.ID) (domain.Agreement, error) {
	if err := s.require(); err != nil {
		return domain.Agreement{}, err
	}
	var a domain.Agreement
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		a, err = scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM entitlement.agreement WHERE id = $1`, id))
		return err
	})
	return a, err
}

func agreementCreateChanges(out domain.Agreement) ([]audit.Change, error) {
	pairs := []struct {
		k string
		v any
	}{
		{"foundationId", out.FoundationID.String()},
		{"reference", out.Reference},
		{"planCode", out.PlanCode},
		{"studentQuota", out.StudentQuota},
		{"startsOn", out.StartsOn.String()},
		{"endsOn", out.EndsOn.String()},
	}
	changes := make([]audit.Change, 0, len(pairs))
	for _, pair := range pairs {
		c, err := auditChange(pair.k, nil, pair.v)
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, nil
}

func agreementDiffChanges(cur, out domain.Agreement) ([]audit.Change, error) {
	pairs := []struct {
		k    string
		oldV any
		newV any
		diff bool
	}{
		{"reference", cur.Reference, out.Reference, cur.Reference != out.Reference},
		{"planCode", cur.PlanCode, out.PlanCode, cur.PlanCode != out.PlanCode},
		{"studentQuota", cur.StudentQuota, out.StudentQuota, cur.StudentQuota != out.StudentQuota},
		{"startsOn", cur.StartsOn.String(), out.StartsOn.String(), cur.StartsOn != out.StartsOn},
		{"endsOn", cur.EndsOn.String(), out.EndsOn.String(), cur.EndsOn != out.EndsOn},
		// Free text: the audit trail records that it changed and redacts the values.
		{"note", noteText(cur.Note), noteText(out.Note), noteText(cur.Note) != noteText(out.Note)},
	}
	var changes []audit.Change
	for _, p := range pairs {
		if !p.diff {
			continue
		}
		c, err := auditChange(p.k, p.oldV, p.newV)
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, nil
}

func applyAgreementPatch(cur domain.Agreement, in application.UpdateAgreementInput) domain.Agreement {
	next := cur
	if in.Reference != nil {
		next.Reference = *in.Reference
	}
	if in.PlanCode != nil {
		next.PlanCode = *in.PlanCode
	}
	if in.StudentQuota != nil {
		next.StudentQuota = *in.StudentQuota
	}
	if in.StartsOn != nil {
		next.StartsOn = *in.StartsOn
	}
	if in.EndsOn != nil {
		next.EndsOn = *in.EndsOn
	}
	if in.Note != nil {
		next.Note = in.Note
	}
	return next
}

func checkAgreementOverlap(ctx context.Context, tx pgx.Tx, foundationID, excludeID value.ID, start, end value.Date) error {
	var overlaps bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM entitlement.agreement
			WHERE foundation_id = $1 AND id <> $2 AND starts_on <= $4::date AND ends_on >= $3::date
		)`, foundationID, excludeID, start, end).Scan(&overlaps); err != nil {
		return fmt.Errorf("check agreement overlap: %w", err)
	}
	if overlaps {
		return domain.ErrAgreementOverlap
	}
	return nil
}

func noteText(note *string) string {
	if note == nil {
		return ""
	}
	return *note
}

func (s *ConsoleStore) CreateAgreement(ctx context.Context, in application.CreateAgreementInput, now time.Time) (domain.Agreement, bool, error) {
	if err := s.require(); err != nil {
		return domain.Agreement{}, false, err
	}
	var out domain.Agreement
	var replayed bool
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var hash [32]byte
		var err error
		replayed, hash, err = replay(ctx, tx, in.Subject, in.Key, "createAgreement", in, now, &out)
		if replayed || err != nil {
			return err
		}
		if s.Targets == nil {
			return domain.ErrUnavailable
		}
		ok, err := s.Targets.CheckTarget(ctx, tx, in.FoundationID, nil)
		if err != nil {
			return fmt.Errorf("check foundation target: %w", err)
		}
		if !ok {
			return domain.ErrFoundationNotFound
		}
		if err := lock(ctx, tx, "entitlement:agreement:"+in.FoundationID.String()); err != nil {
			return err
		}
		if err := checkAgreementOverlap(ctx, tx, in.FoundationID, value.ID{}, in.StartsOn, in.EndsOn); err != nil {
			return err
		}
		out, err = scanAgreement(tx.QueryRow(ctx, `
			INSERT INTO entitlement.agreement (id, foundation_id, reference, plan_code, student_quota, starts_on, ends_on, note, version, created_by, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,1,$9,$10,$10)
			RETURNING `+agreementCols,
			value.NewID(), in.FoundationID, in.Reference, in.PlanCode, in.StudentQuota, in.StartsOn, in.EndsOn, in.Note, in.ActorSubject, now))
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return domain.ErrAgreementOverlap
			}
			return err
		}
		changes, err := agreementCreateChanges(out)
		if err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, nil, "entitlement.agreement.create", "entitlement.agreement", out.ID, changes, noteText(out.Note)); err != nil {
			return err
		}
		return remember(ctx, tx, in.Subject, in.Key, hash, out, now)
	})
	return out, replayed, err
}

func (s *ConsoleStore) UpdateAgreement(ctx context.Context, in application.UpdateAgreementInput, today value.Date, now time.Time) (domain.Agreement, error) {
	if err := s.require(); err != nil {
		return domain.Agreement{}, err
	}
	var out domain.Agreement
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		cur, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM entitlement.agreement WHERE id = $1 FOR UPDATE`, in.ID))
		if err != nil {
			return err
		}
		if err := lock(ctx, tx, "entitlement:agreement:"+cur.FoundationID.String()); err != nil {
			return err
		}
		if cur.Version != in.ExpectedVersion {
			return domain.VersionConflictError{CurrentVersion: cur.Version}
		}
		next := applyAgreementPatch(cur, in)
		if err := domain.CheckDateEdit(cur.StartsOn, cur.EndsOn, next.StartsOn, next.EndsOn, today); err != nil {
			return err
		}
		if err := checkAgreementOverlap(ctx, tx, cur.FoundationID, cur.ID, next.StartsOn, next.EndsOn); err != nil {
			return err
		}
		var outside bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM entitlement.activation
				WHERE agreement_id = $1 AND (starts_on < $2::date OR ends_on > $3::date)
			)`, cur.ID, next.StartsOn, next.EndsOn).Scan(&outside); err != nil {
			return fmt.Errorf("check activation bounds: %w", err)
		}
		if outside {
			return domain.ErrActivationOutsideAgreement
		}
		out, err = scanAgreement(tx.QueryRow(ctx, `
			UPDATE entitlement.agreement
			SET reference=$2, plan_code=$3, student_quota=$4, starts_on=$5, ends_on=$6, note=$7, version=version+1, updated_at=$8
			WHERE id=$1
			RETURNING `+agreementCols,
			cur.ID, next.Reference, next.PlanCode, next.StudentQuota, next.StartsOn, next.EndsOn, next.Note, now))
		if err != nil {
			return err
		}
		changes, err := agreementDiffChanges(cur, out)
		if err != nil {
			return err
		}
		return s.recordAudit(ctx, tx, nil, "entitlement.agreement.update", "entitlement.agreement", out.ID, changes, noteText(out.Note))
	})
	return out, err
}

const activationCols = `id, agreement_id, unit_id, module, starts_on, ends_on, version, created_by, created_at, updated_at`

func scanActivation(row pgx.Row) (domain.Activation, error) {
	var a domain.Activation
	err := row.Scan(&a.ID, &a.AgreementID, &a.UnitID, &a.Module, &a.StartsOn, &a.EndsOn, &a.Version, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Activation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Activation{}, fmt.Errorf("scan activation: %w", err)
	}
	a.CreatedAt = a.CreatedAt.UTC()
	a.UpdatedAt = a.UpdatedAt.UTC()
	return a, nil
}

type activationCursor struct {
	UnitID   value.ID `json:"u"`
	Module   string   `json:"m"`
	StartsOn string   `json:"s"`
	ID       value.ID `json:"i"`
}

func encodeActivationCursor(a domain.Activation) string {
	raw, _ := json.Marshal(activationCursor{UnitID: a.UnitID, Module: a.Module, StartsOn: a.StartsOn.String(), ID: a.ID}) //nolint:errchkjson // primitive fields
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeActivationCursor(raw string) (activationCursor, value.Date, error) {
	var c activationCursor
	if raw == "" {
		return c, value.Date{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, value.Date{}, domain.ErrInvalidCursor
	}
	if err := json.Unmarshal(b, &c); err != nil || c.UnitID == (value.ID{}) || c.Module == "" || c.ID == (value.ID{}) {
		return c, value.Date{}, domain.ErrInvalidCursor
	}
	d, err := value.ParseDate(c.StartsOn)
	if err != nil {
		return c, value.Date{}, domain.ErrInvalidCursor
	}
	return c, d, nil
}

func (s *ConsoleStore) ListActivations(ctx context.Context, f application.ActivationFilter) ([]domain.Activation, string, error) {
	if err := s.require(); err != nil {
		return nil, "", err
	}
	c, afterStart, err := decodeActivationCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	var afterStartArg any
	if !afterStart.IsZero() {
		afterStartArg = afterStart
	}
	items := make([]domain.Activation, 0, f.Limit)
	var next string
	err = db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM entitlement.agreement WHERE id = $1)`, f.AgreementID).Scan(&exists); err != nil {
			return fmt.Errorf("check agreement exists: %w", err)
		}
		if !exists {
			return domain.ErrNotFound
		}
		rows, err := tx.Query(ctx, `
			SELECT `+activationCols+`
			FROM entitlement.activation
			WHERE agreement_id = $1
			  AND ($2::uuid IS NULL OR unit_id = $2::uuid)
			  AND ($3::text = '' OR module = $3::text)
			  AND ($4::date IS NULL OR (unit_id, module, starts_on, id) > ($5::uuid, $6::text, $4::date, $7::uuid))
			ORDER BY unit_id ASC, module ASC, starts_on ASC, id ASC
			LIMIT $8`,
			f.AgreementID, f.UnitID, f.Module, afterStartArg, c.UnitID, c.Module, c.ID, f.Limit+1)
		if err != nil {
			return fmt.Errorf("list activations: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(items) == f.Limit {
				next = encodeActivationCursor(items[f.Limit-1])
				break
			}
			a, err := scanActivation(rows)
			if err != nil {
				return err
			}
			items = append(items, a)
		}
		return rows.Err()
	})
	return items, next, err
}

func coreSpans(ctx context.Context, tx pgx.Tx, unit value.ID, replaceID *value.ID, replacement *domain.DateRange) ([]domain.DateRange, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, starts_on, ends_on FROM entitlement.activation
		WHERE unit_id = $1 AND module = 'core'
		ORDER BY starts_on ASC, id ASC`, unit)
	if err != nil {
		return nil, fmt.Errorf("read core activations: %w", err)
	}
	defer rows.Close()
	var spans []domain.DateRange
	for rows.Next() {
		var id value.ID
		var r domain.DateRange
		if err := rows.Scan(&id, &r.Start, &r.End); err != nil {
			return nil, fmt.Errorf("scan core activation: %w", err)
		}
		if replaceID != nil && id == *replaceID {
			if replacement != nil {
				spans = append(spans, *replacement)
			}
			continue
		}
		spans = append(spans, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate core activations: %w", err)
	}
	return spans, nil
}

func checkPaidDependentsCovered(ctx context.Context, tx pgx.Tx, unit value.ID, coreID value.ID, nextCore domain.DateRange) error {
	spans, err := coreSpans(ctx, tx, unit, &coreID, &nextCore)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
		SELECT starts_on, ends_on FROM entitlement.activation
		WHERE unit_id = $1 AND module <> 'core'`, unit)
	if err != nil {
		return fmt.Errorf("read paid activations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r domain.DateRange
		if err := rows.Scan(&r.Start, &r.End); err != nil {
			return fmt.Errorf("scan paid activation: %w", err)
		}
		if !domain.CoversRange(spans, r.Start, r.End) {
			return domain.ErrCoreRequired
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate paid activations: %w", err)
	}
	return nil
}

func lockUnitModule(ctx context.Context, tx pgx.Tx, unit value.ID, module string) error {
	// Lock core before paid modules so concurrent core edits cannot interleave.
	if module != "core" {
		if err := lock(ctx, tx, "entitlement:"+unit.String()+":core"); err != nil {
			return err
		}
	}
	return lock(ctx, tx, "entitlement:"+unit.String()+":"+module)
}

func checkActivationOverlap(ctx context.Context, tx pgx.Tx, unit value.ID, module string, excludeID value.ID, start, end value.Date) error {
	var overlaps bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM entitlement.activation
			WHERE unit_id = $1 AND module = $2 AND id <> $3 AND starts_on <= $5::date AND ends_on >= $4::date
		)`, unit, module, excludeID, start, end).Scan(&overlaps); err != nil {
		return fmt.Errorf("check activation overlap: %w", err)
	}
	if overlaps {
		return domain.ErrActivationOverlap
	}
	return nil
}

func ensureCoreCoverage(ctx context.Context, tx pgx.Tx, unit value.ID, module string, excludeCoreID *value.ID, start, end value.Date) error {
	if module == "core" {
		if excludeCoreID == nil {
			return nil
		}
		return checkPaidDependentsCovered(ctx, tx, unit, *excludeCoreID, domain.DateRange{Start: start, End: end})
	}
	spans, err := coreSpans(ctx, tx, unit, nil, nil)
	if err != nil {
		return err
	}
	if !domain.CoversRange(spans, start, end) {
		return domain.ErrCoreRequired
	}
	return nil
}

func activationCreateChanges(out domain.Activation) ([]audit.Change, error) {
	pairs := []struct {
		k string
		v any
	}{
		{"agreementId", out.AgreementID.String()},
		{"unitId", out.UnitID.String()},
		{"module", out.Module},
		{"startsOn", out.StartsOn.String()},
		{"endsOn", out.EndsOn.String()},
	}
	changes := make([]audit.Change, 0, len(pairs))
	for _, pair := range pairs {
		c, err := auditChange(pair.k, nil, pair.v)
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, nil
}

func activationDiffChanges(cur, out domain.Activation) ([]audit.Change, error) {
	var changes []audit.Change
	if cur.StartsOn != out.StartsOn {
		c, err := auditChange("startsOn", cur.StartsOn.String(), out.StartsOn.String())
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	if cur.EndsOn != out.EndsOn {
		c, err := auditChange("endsOn", cur.EndsOn.String(), out.EndsOn.String())
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, nil
}

func (s *ConsoleStore) checkActivationAgreement(ctx context.Context, tx pgx.Tx, agID, unitID value.ID, start, end value.Date) error {
	ag, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM entitlement.agreement WHERE id = $1 FOR SHARE`, agID))
	if err != nil {
		return err
	}
	if s.Targets == nil {
		return domain.ErrUnavailable
	}
	ok, err := s.Targets.CheckTarget(ctx, tx, ag.FoundationID, &unitID)
	if err != nil {
		return fmt.Errorf("check unit target: %w", err)
	}
	if !ok {
		return domain.ErrUnitNotInFoundation
	}
	if !domain.Inside(start, end, ag.StartsOn, ag.EndsOn) {
		return domain.ErrDatesOutsideAgreement
	}
	return nil
}

// checkNewActivation locks the unit's module and refuses what FR-003 to FR-005 refuse.
func (s *ConsoleStore) checkNewActivation(ctx context.Context, tx pgx.Tx, in application.CreateActivationInput, runGuards func(context.Context, any, string, value.ID, value.Date) error) error {
	if err := s.checkActivationAgreement(ctx, tx, in.AgreementID, in.UnitID, in.StartsOn, in.EndsOn); err != nil {
		return err
	}
	if err := lockUnitModule(ctx, tx, in.UnitID, in.Module); err != nil {
		return err
	}
	if err := checkActivationOverlap(ctx, tx, in.UnitID, in.Module, value.ID{}, in.StartsOn, in.EndsOn); err != nil {
		return err
	}
	if err := ensureCoreCoverage(ctx, tx, in.UnitID, in.Module, nil, in.StartsOn, in.EndsOn); err != nil {
		return err
	}
	if runGuards == nil {
		return nil
	}
	return runGuards(ctx, tx, in.Module, in.UnitID, in.StartsOn)
}

// checkActivationEdit refuses new dates that break the agreement, another
// activation, core coverage or the module's guard.
func checkActivationEdit(ctx context.Context, tx pgx.Tx, cur, next domain.Activation, runGuards func(context.Context, any, string, value.ID, value.Date) error) error {
	ag, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM entitlement.agreement WHERE id = $1 FOR SHARE`, cur.AgreementID))
	if err != nil {
		return err
	}
	if !domain.Inside(next.StartsOn, next.EndsOn, ag.StartsOn, ag.EndsOn) {
		return domain.ErrDatesOutsideAgreement
	}
	if err := checkActivationOverlap(ctx, tx, cur.UnitID, cur.Module, cur.ID, next.StartsOn, next.EndsOn); err != nil {
		return err
	}
	if err := ensureCoreCoverage(ctx, tx, cur.UnitID, cur.Module, &cur.ID, next.StartsOn, next.EndsOn); err != nil {
		return err
	}
	if next.StartsOn == cur.StartsOn || runGuards == nil {
		return nil
	}
	return runGuards(ctx, tx, cur.Module, cur.UnitID, next.StartsOn)
}

func (s *ConsoleStore) CreateActivation(ctx context.Context, in application.CreateActivationInput, now time.Time, runGuards func(context.Context, any, string, value.ID, value.Date) error) (domain.Activation, bool, error) {
	if err := s.require(); err != nil {
		return domain.Activation{}, false, err
	}
	var out domain.Activation
	var replayed bool
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var hash [32]byte
		var err error
		replayed, hash, err = replay(ctx, tx, in.Subject, in.Key, "createActivation", in, now, &out)
		if replayed || err != nil {
			return err
		}
		if err := s.checkNewActivation(ctx, tx, in, runGuards); err != nil {
			return err
		}
		out, err = scanActivation(tx.QueryRow(ctx, `
			INSERT INTO entitlement.activation (id, agreement_id, unit_id, module, starts_on, ends_on, version, created_by, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,1,$7,$8,$8)
			RETURNING `+activationCols,
			value.NewID(), in.AgreementID, in.UnitID, in.Module, in.StartsOn, in.EndsOn, in.ActorSubject, now))
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return domain.ErrActivationOverlap
			}
			return err
		}
		changes, err := activationCreateChanges(out)
		if err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, &out.UnitID, "entitlement.activation.create", "entitlement.activation", out.ID, changes, ""); err != nil {
			return err
		}
		if _, err := markActivated(ctx, tx, out.ID, value.DayOf(now), now); err != nil {
			return err
		}
		return remember(ctx, tx, in.Subject, in.Key, hash, out, now)
	})
	return out, replayed, err
}

func (s *ConsoleStore) UpdateActivation(ctx context.Context, in application.UpdateActivationInput, today value.Date, now time.Time, runGuards func(context.Context, any, string, value.ID, value.Date) error) (domain.Activation, error) {
	if err := s.require(); err != nil {
		return domain.Activation{}, err
	}
	var out domain.Activation
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		cur, err := scanActivation(tx.QueryRow(ctx, `SELECT `+activationCols+` FROM entitlement.activation WHERE id = $1 FOR UPDATE`, in.ID))
		if err != nil {
			return err
		}
		if err := lockUnitModule(ctx, tx, cur.UnitID, cur.Module); err != nil {
			return err
		}
		if cur.Version != in.ExpectedVersion {
			return domain.VersionConflictError{CurrentVersion: cur.Version}
		}
		next := cur
		if in.StartsOn != nil {
			next.StartsOn = *in.StartsOn
		}
		if in.EndsOn != nil {
			next.EndsOn = *in.EndsOn
		}
		if err := domain.CheckDateEdit(cur.StartsOn, cur.EndsOn, next.StartsOn, next.EndsOn, today); err != nil {
			return err
		}
		if err := checkActivationEdit(ctx, tx, cur, next, runGuards); err != nil {
			return err
		}
		out, err = scanActivation(tx.QueryRow(ctx, `
			UPDATE entitlement.activation
			SET starts_on=$2, ends_on=$3, version=version+1, updated_at=$4,
			    lapsed_event_at = CASE WHEN ends_on = $3::date THEN lapsed_event_at END
			WHERE id=$1
			RETURNING `+activationCols, cur.ID, next.StartsOn, next.EndsOn, now))
		if err != nil {
			return err
		}
		changes, err := activationDiffChanges(cur, out)
		if err != nil {
			return err
		}
		return s.recordAudit(ctx, tx, &out.UnitID, "entitlement.activation.update", "entitlement.activation", out.ID, changes, "")
	})
	return out, err
}

type quotaCursor struct {
	At time.Time `json:"t"`
	ID value.ID  `json:"i"`
}

func encodeQuotaCursor(r application.QuotaCheckRow) string {
	raw, _ := json.Marshal(quotaCursor{At: r.CheckedAt.UTC(), ID: r.ID}) //nolint:errchkjson // time and UUID
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeQuotaCursor(raw string) (quotaCursor, error) {
	var c quotaCursor
	if raw == "" {
		return c, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, domain.ErrInvalidCursor
	}
	if err := json.Unmarshal(b, &c); err != nil || c.At.IsZero() || c.ID == (value.ID{}) {
		return c, domain.ErrInvalidCursor
	}
	return c, nil
}

func (s *ConsoleStore) ListQuotaChecks(ctx context.Context, f application.QuotaCheckFilter) ([]application.QuotaCheckRow, string, error) {
	if err := s.require(); err != nil {
		return nil, "", err
	}
	c, err := decodeQuotaCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	var afterAt any
	if !c.At.IsZero() {
		afterAt = c.At
	}
	items := make([]application.QuotaCheckRow, 0, f.Limit)
	var next string
	err = db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM entitlement.agreement WHERE id = $1)`, f.AgreementID).Scan(&exists); err != nil {
			return fmt.Errorf("check agreement exists: %w", err)
		}
		if !exists {
			return domain.ErrNotFound
		}
		rows, err := tx.Query(ctx, `
			SELECT id, unit_id, agreement_id, active_count, adding, allowed, checked_at
			FROM entitlement.quota_check
			WHERE agreement_id = $1
			  AND ($2::boolean IS NULL OR allowed = $2::boolean)
			  AND ($3::timestamptz IS NULL OR (checked_at, id) < ($3::timestamptz, $4::uuid))
			ORDER BY checked_at DESC, id DESC
			LIMIT $5`,
			f.AgreementID, f.Allowed, afterAt, c.ID, f.Limit+1)
		if err != nil {
			return fmt.Errorf("list quota checks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(items) == f.Limit {
				next = encodeQuotaCursor(items[f.Limit-1])
				break
			}
			var r application.QuotaCheckRow
			if err := rows.Scan(&r.ID, &r.UnitID, &r.AgreementID, &r.ActiveCount, &r.Adding, &r.Allowed, &r.CheckedAt); err != nil {
				return fmt.Errorf("scan quota check: %w", err)
			}
			r.CheckedAt = r.CheckedAt.UTC()
			items = append(items, r)
		}
		return rows.Err()
	})
	return items, next, err
}

func (s *ConsoleStore) GlobalFlagValues(ctx context.Context) (map[string]bool, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	var out map[string]bool
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		out, err = s.Flags.GlobalValues(ctx, tx)
		return err
	})
	return out, err
}

func (s *ConsoleStore) ListFlagValues(ctx context.Context, f flag.ValueFilter, cursor string, limit int) ([]flag.ValueRow, string, error) {
	if err := s.require(); err != nil {
		return nil, "", err
	}
	var out []flag.ValueRow
	var next string
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		out, next, err = s.Flags.ListValues(ctx, tx, f, cursor, limit)
		if errors.Is(err, flag.ErrInvalidCursor) {
			return domain.ErrInvalidCursor
		}
		return err
	})
	return out, next, err
}

func (s *ConsoleStore) CreateFlagValue(ctx context.Context, in application.CreateFlagValueInput, now time.Time) (flag.ValueRow, bool, error) {
	if err := s.require(); err != nil {
		return flag.ValueRow{}, false, err
	}
	var out flag.ValueRow
	var replayed bool
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var hash [32]byte
		var err error
		replayed, hash, err = replay(ctx, tx, in.Subject, in.Key, "createFlagValue", in, now, &out)
		if replayed || err != nil {
			return err
		}
		if in.UnitID != nil {
			if s.Units == nil {
				return domain.ErrUnavailable
			}
			ok, err := s.Units.UnitExists(ctx, tx, *in.UnitID)
			if err != nil {
				return fmt.Errorf("check flag unit exists: %w", err)
			}
			if !ok {
				return domain.ErrUnitNotFound
			}
		}
		out, err = s.Flags.Create(ctx, tx, in.FlagKey, in.UnitID, in.Enabled, in.ActorSubject, in.Reason)
		if errors.Is(err, flag.ErrValueExists) {
			return domain.ErrFlagValueExists
		}
		if err != nil {
			return err
		}
		changes := []audit.Change{}
		cKey, err := auditChange("key", nil, out.Key)
		if err != nil {
			return err
		}
		cEnabled, err := auditChange("enabled", nil, out.Enabled)
		if err != nil {
			return err
		}
		changes = append(changes, cKey, cEnabled)
		if out.UnitID != nil {
			cUnit, err := auditChange("unitId", nil, out.UnitID.String())
			if err != nil {
				return err
			}
			changes = append(changes, cUnit)
		}
		if err := s.recordAudit(ctx, tx, out.UnitID, "entitlement.flag.update", "flag.value", out.ID, changes, in.Reason); err != nil {
			return err
		}
		return remember(ctx, tx, in.Subject, in.Key, hash, out, now)
	})
	return out, replayed, err
}

func (s *ConsoleStore) UpdateFlagValue(ctx context.Context, in application.UpdateFlagValueInput) (flag.ValueRow, error) {
	if err := s.require(); err != nil {
		return flag.ValueRow{}, err
	}
	var out flag.ValueRow
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		prev, next, err := s.Flags.Update(ctx, tx, in.ID, in.ExpectedVersion, in.Enabled, in.ActorSubject, in.Reason)
		var vc flag.VersionConflictError
		switch {
		case errors.As(err, &vc):
			return domain.VersionConflictError{CurrentVersion: vc.CurrentVersion}
		case errors.Is(err, flag.ErrNotFound):
			return domain.ErrNotFound
		case err != nil:
			return err
		}
		out = next
		cKey, err := auditChange("key", nil, next.Key)
		if err != nil {
			return err
		}
		cEnabled, err := auditChange("enabled", prev.Enabled, next.Enabled)
		if err != nil {
			return err
		}
		changes := []audit.Change{cKey, cEnabled}
		if next.UnitID != nil {
			cUnit, err := auditChange("unitId", nil, next.UnitID.String())
			if err != nil {
				return err
			}
			changes = append(changes, cUnit)
		}
		return s.recordAudit(ctx, tx, next.UnitID, "entitlement.flag.update", "flag.value", next.ID, changes, in.Reason)
	})
	return out, err
}

func (s *ConsoleStore) RemoveFlagValue(ctx context.Context, in application.RemoveFlagValueInput) (flag.ChangeRow, error) {
	if err := s.require(); err != nil {
		return flag.ChangeRow{}, err
	}
	var out flag.ChangeRow
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		out, err = s.Flags.Remove(ctx, tx, in.ID, in.ActorSubject, in.Reason)
		if errors.Is(err, flag.ErrNotFound) {
			return domain.ErrNotFound
		}
		if errors.Is(err, flag.ErrAlreadyRemoved) {
			return domain.ErrAlreadyRemoved
		}
		if err != nil {
			return err
		}
		cKey, err := auditChange("key", nil, out.Key)
		if err != nil {
			return err
		}
		cRemoved, err := auditChange("removed", nil, true)
		if err != nil {
			return err
		}
		changes := []audit.Change{cKey, cRemoved}
		if out.OldEnabled != nil {
			cEnabled, err := auditChange("enabled", *out.OldEnabled, nil)
			if err != nil {
				return err
			}
			changes = append(changes, cEnabled)
		}
		if out.UnitID != nil {
			cUnit, err := auditChange("unitId", nil, out.UnitID.String())
			if err != nil {
				return err
			}
			changes = append(changes, cUnit)
		}
		return s.recordAudit(ctx, tx, out.UnitID, "entitlement.flag.update", "flag.value", in.ID, changes, in.Reason)
	})
	return out, err
}

func (s *ConsoleStore) ListFlagChanges(ctx context.Context, f flag.ChangeFilter, cursor string, limit int) ([]flag.ChangeRow, string, error) {
	if err := s.require(); err != nil {
		return nil, "", err
	}
	var out []flag.ChangeRow
	var next string
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		out, next, err = s.Flags.Changes(ctx, tx, f, cursor, limit)
		if errors.Is(err, flag.ErrInvalidCursor) {
			return domain.ErrInvalidCursor
		}
		return err
	})
	return out, next, err
}

// Coverage reads an agreement with the periods its units may use modules.
func (s *ConsoleStore) Coverage(ctx context.Context, agreement value.ID) (domain.Coverage, error) {
	if err := s.require(); err != nil {
		return domain.Coverage{}, err
	}
	var out domain.Coverage
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		a, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM entitlement.agreement WHERE id = $1`, agreement))
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+activationCols+` FROM entitlement.activation WHERE agreement_id = $1`, agreement)
		if err != nil {
			return fmt.Errorf("read activations: %w", err)
		}
		activations, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Activation, error) { return scanActivation(row) })
		if err != nil {
			return fmt.Errorf("read activations: %w", err)
		}
		out = domain.CoverageOf(a, activations)
		return nil
	})
	return out, err
}
