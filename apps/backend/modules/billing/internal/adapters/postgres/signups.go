package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Signups is the PostgreSQL application.SignupStore.
type Signups struct {
	Pool    *pgxpool.Pool
	Console db.ConsolePool
	Audit   audit.Service
}

var _ application.SignupStore = (*Signups)(nil)

func (r *Signups) Offer(ctx context.Context) ([]domain.Plan, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+selectPlanCols+` FROM billing.plan WHERE published AND active ORDER BY rate_per_student_month * term_multiplier_bp, code LIMIT 50`)
	if err != nil {
		return nil, fmt.Errorf("read published plans: %w", err)
	}
	plans, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Plan, error) { return scanPlan(row) })
	if err != nil {
		return nil, fmt.Errorf("read published plans: %w", err)
	}
	return plans, nil
}

const signupRows = `SELECT id, state, foundation_name, plan_code, modules, coalesce(note, ''), coalesce(contact_name, ''), coalesce(contact_role, ''),
 coalesce(contact_phone, ''), coalesce(contact_email, ''), foundation_id, coalesce(decline_reason, ''), decided_at, submitted_at, version FROM billing.signup `

func scanSignup(row pgx.CollectableRow) (domain.Signup, error) {
	var s domain.Signup
	err := row.Scan(&s.ID, &s.State, &s.FoundationName, &s.PlanCode, &s.Modules, &s.Note, &s.Contact.Name, &s.Contact.Role,
		&s.Contact.Phone, &s.Contact.Email, &s.FoundationID, &s.DeclineReason, &s.DecidedAt, &s.SubmittedAt, &s.Version)
	return s, err //nolint:wrapcheck // The callers say what they were reading.
}

// signups reads requests with their units; where narrows both queries over billing.signup.
func signups(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]domain.Signup, error) {
	rows, err := tx.Query(ctx, signupRows+where, args...)
	if err != nil {
		return nil, fmt.Errorf("read sign-ups: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanSignup)
	if err != nil {
		return nil, fmt.Errorf("read sign-ups: %w", err)
	}
	at := make(map[value.ID]int, len(found))
	ids := make([]value.ID, len(found))
	for i, s := range found {
		at[s.ID], ids[i] = i, s.ID
	}
	rows, err = tx.Query(ctx, `SELECT signup_id, name, level, coalesce(npsn, ''), coalesce(nsm, ''), students FROM billing.signup_unit
WHERE signup_id = ANY($1) ORDER BY signup_id, position`, ids)
	if err != nil {
		return nil, fmt.Errorf("read sign-up units: %w", err)
	}
	var id value.ID
	var u domain.SignupUnit
	_, err = pgx.ForEachRow(rows, []any{&id, &u.Name, &u.Level, &u.NPSN, &u.NSM, &u.Students}, func() error {
		found[at[id]].Units = append(found[at[id]].Units, u)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read sign-up units: %w", err)
	}
	return found, nil
}

// asApplicant runs fn where the row policies show only this person's requests, one of their changes at a time.
func (r *Signups) asApplicant(ctx context.Context, applicant string, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('billing.applicant', $1, true), pg_advisory_xact_lock(hashtextextended($1, 0))`, applicant); err != nil {
			return fmt.Errorf("scope to applicant: %w", err)
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("own sign-up: %w", err)
	}
	return nil
}

const latestSignup = `ORDER BY id DESC LIMIT 1`

func latest(ctx context.Context, tx pgx.Tx) (domain.Signup, error) {
	found, err := signups(ctx, tx, latestSignup)
	if err != nil {
		return domain.Signup{}, err
	}
	if len(found) == 0 {
		return domain.Signup{}, domain.ErrSignupNotFound
	}
	return found[0], nil
}

func (r *Signups) Latest(ctx context.Context, applicant string) (domain.Signup, error) {
	var out domain.Signup
	err := r.asApplicant(ctx, applicant, func(tx pgx.Tx) error {
		var err error
		out, err = latest(ctx, tx)
		return err
	})
	return out, err
}

func (r *Signups) Send(ctx context.Context, applicant string, version int32, in domain.Signup) error {
	return r.asApplicant(ctx, applicant, func(tx pgx.Tx) error {
		last, err := latest(ctx, tx)
		if err != nil && !errors.Is(err, domain.ErrSignupNotFound) {
			return err
		}
		switch {
		case last.State == domain.SignupAccepted:
			return domain.ErrSignupAccepted
		case last.State == domain.SignupSubmitted:
			return change(ctx, tx, last, version, in)
		case version != 0:
			return domain.ErrSignupDecided
		}
		return add(ctx, tx, applicant, in)
	})
}

func add(ctx context.Context, tx pgx.Tx, applicant string, in domain.Signup) error {
	var recent int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM billing.signup WHERE submitted_at > $1`, in.SubmittedAt.Add(-domain.SignupWindow)).Scan(&recent); err != nil {
		return fmt.Errorf("count sign-ups: %w", err)
	}
	if recent >= domain.SignupLimit {
		return domain.ErrSignupLimit
	}
	_, err := tx.Exec(ctx, `INSERT INTO billing.signup (id, applicant, foundation_name, plan_code, modules, note, contact_name, contact_role, contact_phone, contact_email, submitted_at)
VALUES ($1, $2, $3, $4, $5, nullif($6, ''), $7, $8, $9, $10, $11)`, in.ID, applicant, in.FoundationName, in.PlanCode, in.Modules, in.Note,
		in.Contact.Name, in.Contact.Role, in.Contact.Phone, in.Contact.Email, in.SubmittedAt)
	if err != nil {
		return fmt.Errorf("save sign-up: %w", err)
	}
	return addUnits(ctx, tx, in.ID, in.Units)
}

// change waits for a decision that is being taken and then refuses, so what was decided stays as it was read (BR-002).
func change(ctx context.Context, tx pgx.Tx, last domain.Signup, version int32, in domain.Signup) error {
	if version != 0 && (in.ID != last.ID || version != last.Version) {
		return domain.ErrSignupDecided
	}
	tag, err := tx.Exec(ctx, `UPDATE billing.signup SET foundation_name = $2, plan_code = $3, modules = $4, note = nullif($5, ''), contact_name = $6, contact_role = $7,
 contact_phone = $8, contact_email = $9, version = version + 1 WHERE id = $1 AND state = 'submitted' AND version = $10`, last.ID, in.FoundationName, in.PlanCode, in.Modules, in.Note,
		in.Contact.Name, in.Contact.Role, in.Contact.Phone, in.Contact.Email, last.Version)
	if err != nil {
		return fmt.Errorf("change sign-up: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSignupDecided
	}
	if _, err := tx.Exec(ctx, `DELETE FROM billing.signup_unit WHERE signup_id = $1`, last.ID); err != nil {
		return fmt.Errorf("replace sign-up units: %w", err)
	}
	return addUnits(ctx, tx, last.ID, in.Units)
}

func addUnits(ctx context.Context, tx pgx.Tx, id value.ID, units []domain.SignupUnit) error {
	b := &pgx.Batch{}
	for i, u := range units {
		b.Queue(`INSERT INTO billing.signup_unit (signup_id, position, name, level, npsn, nsm, students) VALUES ($1, $2, $3, $4, nullif($5, ''), nullif($6, ''), $7)`,
			id, i+1, u.Name, u.Level, u.NPSN, u.NSM, u.Students)
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("save sign-up units: %w", err)
	}
	return nil
}

// erased clears what identifies the sender (FR-006).
const erased = `note = NULL, contact_name = NULL, contact_role = NULL, contact_phone = NULL, contact_email = NULL, version = version + 1`

func (r *Signups) Cancel(ctx context.Context, applicant string) error {
	return r.asApplicant(ctx, applicant, func(tx pgx.Tx) error {
		last, err := latest(ctx, tx)
		if err != nil || last.State == domain.SignupCancelled {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE billing.signup SET state = 'cancelled', `+erased+` WHERE id = $1 AND state = 'submitted'`, last.ID)
		if err != nil {
			return fmt.Errorf("cancel sign-up: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrSignupDecided
		}
		return nil
	})
}

// List gives a queue its oldest request first: those that wait for an answer have waited longest. Every other list starts
// with the newest.
func (r *Signups) List(ctx context.Context, state, cursor string, limit int) (domain.SignupPage, error) {
	page := domain.SignupPage{}
	var after *value.ID
	if cursor != "" {
		id, err := value.ParseID(cursor)
		if err != nil {
			return page, domain.ErrInvalidCursor
		}
		after = &id
	}
	where := `WHERE ($1 = '' OR state = $1) AND ($2::uuid IS NULL OR id < $2) ORDER BY id DESC LIMIT $3`
	if state == domain.SignupSubmitted {
		where = `WHERE state = $1 AND ($2::uuid IS NULL OR id > $2) ORDER BY id LIMIT $3`
	}
	err := inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		var err error
		page.Items, err = signups(ctx, tx, where, state, after, limit+1)
		return err
	})
	if err != nil {
		return page, err
	}
	if len(page.Items) > limit {
		page.Items = page.Items[:limit]
		page.NextCursor = page.Items[limit-1].ID.String()
	}
	return page, nil
}

func (r *Signups) Get(ctx context.Context, id value.ID) (domain.Signup, error) {
	var out domain.Signup
	err := inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		found, err := signups(ctx, tx, `WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return domain.ErrSignupNotFound
		}
		out = found[0]
		return nil
	})
	return out, err
}

func (r *Signups) Decide(ctx context.Context, d application.SignupDecision, rec domain.AuditRecord) error {
	return inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		tag, err := decide(ctx, tx, d)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			return recordPlatformAudit(ctx, tx, r.Audit, rec)
		}
		var state string
		var version int32
		err = tx.QueryRow(ctx, `SELECT state, version FROM billing.signup WHERE id = $1`, d.Signup).Scan(&state, &version)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSignupNotFound
		}
		if err != nil {
			return fmt.Errorf("read sign-up state: %w", err)
		}
		if state != domain.SignupSubmitted {
			return domain.ErrSignupDecided
		}
		return domain.VersionConflictError{CurrentVersion: version}
	})
}

func decide(ctx context.Context, tx pgx.Tx, d application.SignupDecision) (pgconn.CommandTag, error) {
	set, detail := `state = 'accepted', foundation_id = $3, version = version + 1`, any(d.Foundation)
	if d.Foundation == nil {
		set, detail = `state = 'declined', decline_reason = $3, `+erased, d.Reason
	}
	tag, err := tx.Exec(ctx, `UPDATE billing.signup SET `+set+`, decided_by = $4, decided_at = $5 WHERE id = $1 AND state = 'submitted' AND version = $2`,
		d.Signup, d.Version, detail, d.By, d.At)
	if err != nil {
		return tag, fmt.Errorf("decide sign-up: %w", err)
	}
	return tag, nil
}
