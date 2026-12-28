// Package postgres persists privacy decisions under the caller's tenant scope.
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
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

type Consent struct {
	People    people.Service
	Clock     value.Clock
	Pool      *pgxpool.Pool
	Audit     audit.Service
	Documents document.UploadClaimer
}

func (c Consent) Latest(ctx context.Context, student, guardian value.ID, purpose string) (value.ID, error) {
	var id value.ID
	err := db.InTenantBatch(ctx, c.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT d.authority_id,d.decision FROM consent_decision d JOIN consent_purpose p ON d.purpose_id=p.id
 WHERE d.student_id=$1 AND d.guardian_id=$2 AND p.code=$3 AND p.active
 ORDER BY d.decided_on DESC,d.recorded_at DESC,d.id DESC LIMIT 1`, student, guardian, purpose).QueryRow(func(row pgx.Row) error {
			var decision string
			err := row.Scan(&id, &decision)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if decision != "given" {
				id = value.ID{}
			}
			if err != nil {
				return fmt.Errorf("latest: %w", err)
			}
			return nil
		})
	})
	return id, err
}

// ChildProcessing answers other modules' question about one child inside their own transaction.
type ChildProcessing struct {
	Consent Consent
	People  people.Service
	Clock   value.Clock
	Enabled bool
}

// CheckChildProcessing returns application.Refused without consent, and any other error when the check could not run.
func (c ChildProcessing) CheckChildProcessing(ctx context.Context, tx pgx.Tx, student value.ID, purpose string) error {
	permitted, err := c.CheckChildrenProcessing(ctx, tx, []value.ID{student}, purpose)
	if err != nil {
		return err
	}
	if !permitted[student] {
		return application.Refused
	}
	return nil
}

// CheckChildrenProcessing returns the children whose data may be used. While the check is switched off that is nobody.
func (c ChildProcessing) CheckChildrenProcessing(ctx context.Context, tx pgx.Tx, students []value.ID, purpose string) (map[value.ID]bool, error) {
	if !c.Enabled {
		return nil, nil
	}
	if c.People == nil {
		return nil, application.Unavailable
	}
	standing, err := c.Consent.standing(ctx, tx, students, purpose)
	if err != nil {
		return nil, err
	}
	var pairs []people.ChildGuardian
	for student, decisions := range standing {
		for _, s := range decisions {
			pairs = append(pairs, people.ChildGuardian{Student: student, Guardian: s.Guardian})
		}
	}
	authorities, err := c.People.GuardianAuthoritiesIn(ctx, tx, pairs, value.Today(c.Clock))
	if err != nil {
		return nil, fmt.Errorf("check guardian authority: %w", err)
	}
	permitted := make(map[value.ID]bool, len(students))
	for _, student := range students {
		current := map[value.ID]value.ID{}
		for _, s := range standing[student] {
			if id, ok := authorities[people.ChildGuardian{Student: student, Guardian: s.Guardian}]; ok {
				current[s.Guardian] = id
			}
		}
		permitted[student] = application.MayProcess(standing[student], current)
	}
	return permitted, nil
}

// standing reads each guardian's latest decision in tx and holds the purpose, so a withdrawal waits for tx to end.
func (c Consent) standing(ctx context.Context, tx pgx.Tx, students []value.ID, purpose string) (map[value.ID][]application.Standing, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended(id::text,0)) FROM privacy.consent_purpose WHERE code=$1 AND active`, purpose); err != nil {
		return nil, fmt.Errorf("hold consent purpose: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (d.student_id,d.guardian_id) d.student_id,d.guardian_id,d.authority_id,d.decision
 FROM privacy.consent_decision d JOIN privacy.consent_purpose p ON p.id=d.purpose_id
 WHERE d.unit_id=tenancy.current_unit() AND d.student_id=ANY($1) AND p.code=$2 AND p.active
 ORDER BY d.student_id,d.guardian_id,d.decided_on DESC,d.recorded_at DESC,d.id DESC`, students, purpose)
	if err != nil {
		return nil, fmt.Errorf("read child consent: %w", err)
	}
	out := map[value.ID][]application.Standing{}
	var student value.ID
	var one application.Standing
	_, err = pgx.ForEachRow(rows, []any{&student, &one.Guardian, &one.Authority, &one.Decision}, func() error {
		out[student] = append(out[student], one)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read child consent: %w", err)
	}
	return out, nil
}

func (c Consent) Append(ctx context.Context, d application.Decision, key string, controller, processor value.ID) (application.Decision, error) {
	actor, ok := tenancy.ActorFrom(ctx)
	if !ok || c.Audit == nil {
		return application.Decision{}, application.Unavailable
	}
	err := pgx.BeginFunc(ctx, c.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, d.PurposeID.String()); err != nil {
			return fmt.Errorf("append: %w", err)
		}
		var existing application.Decision
		err := tx.QueryRow(ctx, `SELECT id,student_id,guardian_id,authority_id,purpose_id,decision,notice_id,evidence,upload_id,decided_on,recorded_at
 FROM consent_decision WHERE recorded_by=$1 AND submission_key=$2`, actor.Subject, key).Scan(&existing.ID, &existing.StudentID, &existing.GuardianID, &existing.AuthorityID, &existing.PurposeID, &existing.Decision, &existing.NoticeID, &existing.Evidence, &existing.UploadID, &existing.DecidedOn, &existing.RecordedAt)
		if err == nil {
			if !sameDecision(d, existing) {
				return application.Replay
			}
			d = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("append: %w", err)
		}
		if d.Decision != "withdrawn" {
			if err := c.holdAuthority(ctx, tx, d); err != nil {
				return err
			}
		}
		if err := validate(ctx, tx, d); err != nil {
			return err
		}
		if err := c.claimEvidence(ctx, tx, d); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO consent_decision(id,student_id,guardian_id,authority_id,purpose_id,decision,notice_id,evidence,upload_id,decided_on,controller_ref,processor_ref,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING recorded_at`, d.ID, d.StudentID, d.GuardianID, d.AuthorityID, d.PurposeID, d.Decision, d.NoticeID, d.Evidence, d.UploadID, d.DecidedOn, controller, processor, actor.Subject, key).Scan(&d.RecordedAt)
		if err != nil {
			return fmt.Errorf("append: %w", err)
		}
		return c.Audit.Record(ctx, tx, audit.Entry{Action: "privacy.consent.record", TargetType: "privacy.consent_decision", TargetID: d.ID, Changes: []audit.Change{{Field: "decision", Secret: true}}})
	})
	if err != nil {
		return application.Decision{}, fmt.Errorf("record consent: %w", err)
	}
	return d, nil
}

func (c Consent) claimEvidence(ctx context.Context, tx pgx.Tx, d application.Decision) error {
	if d.Evidence == "signed_form" {
		if c.Documents == nil || d.UploadID == nil {
			return application.Evidence
		}
		if _, err := c.Documents.ClaimUpload(ctx, tx, nil, *d.UploadID, "privacy.consent_form"); err != nil {
			return application.Evidence
		}
	}
	return nil
}

func (c Consent) holdAuthority(ctx context.Context, tx pgx.Tx, d application.Decision) error {
	if c.People == nil || c.Clock == nil {
		return application.Unavailable
	}
	pair := people.ChildGuardian{Student: d.StudentID, Guardian: d.GuardianID}
	today := value.Today(c.Clock)
	for _, on := range []value.Date{d.DecidedOn, today} {
		ids, err := c.People.GuardianAuthoritiesIn(ctx, tx, []people.ChildGuardian{pair}, on)
		if err != nil {
			return fmt.Errorf("hold guardian authority: %w", err)
		}
		if id, ok := ids[pair]; !ok || id != d.AuthorityID {
			return application.Authority
		}
		if d.DecidedOn == today {
			break
		}
	}
	return nil
}

func validate(ctx context.Context, tx pgx.Tx, d application.Decision) error {
	if d.Decision == "withdrawn" {
		return allowed(tx.QueryRow(ctx, `SELECT decision='given' AND authority_id=$4 AND notice_id=$5 AND decided_on<=$6 FROM consent_decision
 WHERE student_id=$1 AND guardian_id=$2 AND purpose_id=$3 ORDER BY decided_on DESC,recorded_at DESC,id DESC LIMIT 1`, d.StudentID, d.GuardianID, d.PurposeID, d.AuthorityID, d.NoticeID, d.DecidedOn), application.Authority)
	}
	if err := allowed(tx.QueryRow(ctx, `SELECT active FROM consent_purpose WHERE id=$1`, d.PurposeID), application.Inactive); err != nil {
		return err
	}
	return allowed(tx.QueryRow(ctx, `SELECT id=$1 FROM notice WHERE effective_from<=$2 ORDER BY effective_from DESC,version DESC LIMIT 1`, d.NoticeID, d.DecidedOn), application.WrongNotice)
}

// allowed answers refusal when the row is missing or says no. A query that failed keeps its own error.
func allowed(row pgx.Row, refusal error) error {
	var ok bool
	if err := row.Scan(&ok); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("check consent: %w", err)
	}
	if !ok {
		return refusal
	}
	return nil
}

func sameUpload(a, b *value.ID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

func (c Consent) ConsentRoles(ctx context.Context, f value.ID, on value.Date) (controller, processor value.ID, err error) {
	err = db.InTenantBatch(ctx, c.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT controller_ref,processor_ref FROM consent_roles WHERE foundation_id=$1 AND effective_from<=$2
 AND (effective_until IS NULL OR effective_until>=$2)`, f, on).Query(func(rows pgx.Rows) error {
			pair, e := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[struct{ Controller, Processor value.ID }])
			controller, processor = pair.Controller, pair.Processor
			if e != nil {
				return fmt.Errorf("consent roles: %w", e)
			}
			return nil
		})
	})
	return controller, processor, err
}

func sameDecision(d, existing application.Decision) bool {
	return d.StudentID == existing.StudentID && d.GuardianID == existing.GuardianID && d.PurposeID == existing.PurposeID && d.NoticeID == existing.NoticeID && d.AuthorityID == existing.AuthorityID && d.Decision == existing.Decision && d.DecidedOn == existing.DecidedOn && d.Evidence == existing.Evidence && sameUpload(d.UploadID, existing.UploadID)
}
