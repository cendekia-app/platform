package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func links(ctx context.Context, tx pgx.Tx, student, guardian *value.ID, ended bool, on value.Date) ([]application.Link, error) {
	rows, err := tx.Query(ctx, `SELECT l.id,l.student_id,l.guardian_id,s.full_name,coalesce(g.full_name,''),l.relationship,
 CASE WHEN a.id IS NULL THEN 'unverified' WHEN l.ended_at IS NOT NULL OR a.revokes_id IS NOT NULL THEN 'revoked'
 WHEN a.valid_until<=$4 THEN 'expired' WHEN a.valid_from>$4 THEN 'unverified' ELSE 'verified' END,
 a.id,e.document,CASE WHEN a.revokes_id IS NULL THEN a.checked_at END,a.valid_until,l.is_primary,l.started_at,l.ended_at,l.version
 FROM people.guardian_link l JOIN people.student s ON s.id=l.student_id LEFT JOIN people.guardian g ON g.id=l.guardian_id
 LEFT JOIN LATERAL (SELECT * FROM people.guardian_authority WHERE link_id=l.id ORDER BY revision DESC LIMIT 1) a ON true
 LEFT JOIN people.guardian_evidence e ON e.id=a.evidence_ref
 WHERE ($1::uuid IS NULL OR l.student_id=$1) AND ($2::uuid IS NULL OR l.guardian_id=$2) AND ($3 OR l.ended_at IS NULL)
 ORDER BY l.is_primary DESC,l.started_at,l.id`, student, guardian, ended, on)
	if err != nil {
		return nil, peopleError("links", err)
	}
	result, err := pgx.CollectRows(rows, pgx.RowToStructByPos[application.Link])
	return result, peopleError("read guardian links", err)
}

func (s *StudentStore) StudentLinks(ctx context.Context, id value.ID, ended bool, now time.Time) (out []application.Link, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		var exists bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.student WHERE id=$1)`, id).Scan(&exists); e != nil {
			return peopleError("student links", e)
		}
		if !exists {
			return domain.ErrNotFound
		}
		var e error
		out, e = links(ctx, tx, &id, nil, ended, value.DayOf(now))
		return e
	})
	return out, err
}

func (s *StudentStore) GuardianAuthority(ctx context.Context, student, guardian value.ID, on value.Date) (id value.ID, from value.Date, until *value.Date, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		return guardianErr(tx.QueryRow(ctx, `SELECT id,valid_from,valid_until FROM
 (SELECT a.* FROM people.guardian_link l JOIN people.guardian_authority a ON a.link_id=l.id
 WHERE l.student_id=$1 AND l.guardian_id=$2 AND l.ended_at IS NULL ORDER BY a.revision DESC LIMIT 1) latest
 WHERE revokes_id IS NULL AND valid_from<=$3 AND (valid_until IS NULL OR valid_until>$3)`, student, guardian, on).Scan(&id, &from, &until))
	})
	return
}

// GuardianAuthorities reads the authority in force for each pair, by the same rule as GuardianAuthority.
func (s *StudentStore) GuardianAuthorities(ctx context.Context, pairs []application.ChildGuardian, on value.Date) (map[application.ChildGuardian]value.ID, error) {
	var out map[application.ChildGuardian]value.ID
	err := s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		var err error
		out, err = readAuthorities(ctx, tx, pairs, on, false)
		return err
	})
	return out, err
}

func (s *StudentStore) GuardianAuthoritiesIn(ctx context.Context, tx pgx.Tx, pairs []application.ChildGuardian, on value.Date) (map[application.ChildGuardian]value.ID, error) {
	return readAuthorities(ctx, tx, pairs, on, true)
}

func readAuthorities(ctx context.Context, tx pgx.Tx, pairs []application.ChildGuardian, on value.Date, hold bool) (map[application.ChildGuardian]value.ID, error) {
	out := make(map[application.ChildGuardian]value.ID, len(pairs))
	if len(pairs) == 0 {
		return out, nil
	}
	students, guardians := make([]value.ID, len(pairs)), make([]value.ID, len(pairs))
	for i, p := range pairs {
		students[i], guardians[i] = p.Student, p.Guardian
	}

	if hold {
		var readOnly bool
		if err := tx.QueryRow(ctx, "SELECT current_setting('transaction_read_only')::boolean").Scan(&readOnly); err != nil {
			return nil, peopleError("check authority transaction", err)
		}
		// editLink locks the child before creating, replacing or ending a link. A new statement after a wait sees the committed authority.
		if !readOnly {
			if _, err := tx.Exec(ctx, `SELECT id FROM people.student WHERE id=ANY($1::uuid[]) ORDER BY id FOR SHARE`, students); err != nil {
				return nil, peopleError("hold guardian links", err)
			}
		}
	}
	rows, err := tx.Query(ctx, `SELECT student_id,guardian_id,id FROM
 (SELECT DISTINCT ON (l.student_id,l.guardian_id) l.student_id,l.guardian_id,a.id,a.revokes_id,a.valid_from,a.valid_until
 FROM unnest($1::uuid[],$2::uuid[]) AS wanted(student,guardian)
 JOIN people.guardian_link l ON l.student_id=wanted.student AND l.guardian_id=wanted.guardian AND l.ended_at IS NULL
 JOIN people.guardian_authority a ON a.link_id=l.id ORDER BY l.student_id,l.guardian_id,a.revision DESC) latest
 WHERE revokes_id IS NULL AND valid_from<=$3 AND (valid_until IS NULL OR valid_until>$3)`, students, guardians, on)
	if err != nil {
		return out, peopleError("guardian authorities", err)
	}
	var pair application.ChildGuardian
	var id value.ID
	_, err = pgx.ForEachRow(rows, []any{&pair.Student, &pair.Guardian, &id}, func() error {
		out[pair] = id
		return nil
	})
	return out, peopleError("guardian authorities", err)
}

// ChildrenOf lists a guardian's children of the unit with authority in force, by the same rule as GuardianAuthority.
func (s *StudentStore) ChildrenOf(ctx context.Context, guardian value.ID, on value.Date) (out []application.GuardedChild, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		rows, err := tx.Query(ctx, `SELECT student_id,full_name,id FROM
 (SELECT DISTINCT ON (l.id) l.student_id,st.full_name,a.id,a.revokes_id,a.valid_from,a.valid_until
 FROM people.guardian_link l JOIN people.student st ON st.id=l.student_id JOIN people.guardian_authority a ON a.link_id=l.id
 WHERE l.guardian_id=$1 AND l.ended_at IS NULL ORDER BY l.id,a.revision DESC) latest
 WHERE revokes_id IS NULL AND valid_from<=$2 AND (valid_until IS NULL OR valid_until>$2) ORDER BY full_name,student_id LIMIT 50`, guardian, on)
		if err != nil {
			return peopleError("children of guardian", err)
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[application.GuardedChild])
		return peopleError("children of guardian", err)
	})
	return out, err
}

func (s *StudentStore) EditLink(ctx context.Context, in application.LinkEdit, now time.Time) (out application.Link, err error) {
	err = guardianWrite(ctx, s, in.Key, in, &out, func(tx pgx.Tx, unit value.ID) (value.ID, error) {
		var e error
		out, e = editLink(ctx, tx, unit, in, now, false)
		if e != nil {
			return out.ID, e
		}
		action := "update"
		if in.Version == 0 {
			action = "create"
		} else if in.Reason != "" {
			action = "end"
		}
		return out.ID, s.audit.Record(ctx, tx, application.AuditEntry{Permission: "people.guardian_link." + action, TargetID: out.ID})
	})
	return out, err
}

func resolveGuardian(ctx context.Context, tx pgx.Tx, in application.LinkEdit, now time.Time) (value.ID, error) {
	var id value.ID
	if in.Token != "" {
		digest := sha256.Sum256([]byte(in.Token))
		err := tx.QueryRow(ctx, `DELETE FROM people.guardian_match WHERE token_digest=$1 AND subject=$2 AND expires_at>$3 RETURNING guardian_id`, digest[:], subject(ctx), now).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return id, domain.ErrMatchTokenInvalid
		}
		return id, peopleError("resolve guardian", err)
	}
	err := tx.QueryRow(ctx, `SELECT id FROM people.guardian WHERE id=$1`, in.Guardian).Scan(&id)
	return id, guardianErr(err)
}

// Lock the child before any link, including the primary displaced by this write.
func editLink(ctx context.Context, tx pgx.Tx, unit value.ID, in application.LinkEdit, now time.Time, first bool) (out application.Link, err error) {
	create := in.Version == 0
	if create {
		in.ID = value.NewID()
		if !first {
			in.Guardian, err = resolveGuardian(ctx, tx, in, now)
			if err != nil {
				return out, err
			}
		}
	} else if err = tx.QueryRow(ctx, `SELECT student_id,guardian_id FROM people.guardian_link WHERE id=$1`, in.ID).Scan(&in.Student, &in.Guardian); err != nil {
		return out, guardianErr(err)
	}
	var status string
	if err = tx.QueryRow(ctx, `SELECT status FROM people.student WHERE id=$1 FOR UPDATE`, in.Student).Scan(&status); err != nil {
		return out, guardianErr(err)
	}
	if status != "active" && in.Reason == "" {
		return out, domain.ErrStudentReadOnly
	}
	if in.Primary != nil && *in.Primary {
		_, err = tx.Exec(ctx, `UPDATE people.guardian_link SET is_primary=false,version=version+1 WHERE student_id=$1 AND is_primary AND ended_at IS NULL AND id<>$2`, in.Student, in.ID)
		if err != nil {
			return out, peopleError("edit link", err)
		}
	}
	if create {
		_, err = tx.Exec(ctx, `INSERT INTO people.guardian_link(id,guardian_id,student_id,relationship,is_primary,started_at) VALUES($1,$2,$3,$4,$5,$6)`, in.ID, in.Guardian, in.Student, in.Relationship, in.Primary, now)
	} else {
		err = changeLink(ctx, tx, in, now)
	}
	if err != nil {
		return out, guardianErr(err)
	}
	return linkResult(ctx, tx, unit, in, now)
}
func linkResult(ctx context.Context, tx pgx.Tx, unit value.ID, in application.LinkEdit, now time.Time) (out application.Link, err error) {
	create := in.Version == 0
	rows, err := links(ctx, tx, &in.Student, &in.Guardian, true, value.DayOf(now))
	if err != nil {
		return out, err
	}
	for _, row := range rows {
		if row.ID != in.ID {
			continue
		}
		if create || in.Reason != "" {
			name := "guardian_linked"
			if !create {
				name = "guardian_unlinked"
			}
			err = publishPeople(ctx, tx, unit, now, name, map[string]any{"linkId": in.ID, "guardianId": in.Guardian, "studentId": in.Student, "unitId": unit, "isPrimary": row.Primary, "active": create})
		}
		return row, err
	}
	return out, domain.ErrNotFound
}

func changeLink(ctx context.Context, tx pgx.Tx, in application.LinkEdit, now time.Time) error {
	var version int32
	var ended bool
	if err := tx.QueryRow(ctx, `SELECT version,ended_at IS NOT NULL FROM people.guardian_link WHERE id=$1 FOR UPDATE`, in.ID).Scan(&version, &ended); err != nil {
		return peopleError("change link", err)
	}
	if ended {
		return application.ErrLinkEnded
	}
	if version != in.Version {
		return domain.ErrVersionMismatch
	}
	if in.Authority != nil {
		if err := appendAuthority(ctx, tx, in.ID, *in.Authority, now); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `UPDATE people.guardian_link SET relationship=coalesce(nullif($2,''),relationship),
 is_primary=CASE WHEN $4<>'' THEN false ELSE coalesce($3,is_primary) END,ended_at=CASE WHEN $4<>'' THEN $5::timestamptz END,
 end_reason=nullif($4,''),version=version+1 WHERE id=$1`, in.ID, in.Relationship, in.Primary, in.Reason, now)
	return peopleError("change link", err)
}

func appendAuthority(ctx context.Context, tx pgx.Tx, link value.ID, a application.Authority, now time.Time) error {
	var revision int
	var previous *value.ID
	err := tx.QueryRow(ctx, `SELECT revision,CASE WHEN revokes_id IS NULL THEN id END FROM people.guardian_authority WHERE link_id=$1 ORDER BY revision DESC LIMIT 1`, link).Scan(&revision, &previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return peopleError("append authority", err)
	}
	var evidence *value.ID
	if a.Revoke {
		if previous == nil {
			return application.ErrEvidence
		}
		a.From = value.DayOf(now)
	} else {
		if err := a.Check(value.DayOf(now)); err != nil {
			return err
		}
		if err := authorityEvidence(ctx, tx, &a); err != nil {
			return err
		}
		evidence = &a.Evidence
		previous = nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO people.guardian_authority(id,link_id,revision,basis,evidence_ref,valid_from,valid_until,checked_by,checked_at,revokes_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, value.NewID(), link, revision+1, nilIfEmpty(a.Basis), evidence, a.From, a.Until, a.Verifier, now, previous)
	return peopleError("append authority", err)
}

// authorityEvidence records the document the operator saw, or finds the evidence the unit already holds.
func authorityEvidence(ctx context.Context, tx pgx.Tx, a *application.Authority) error {
	if a.Document != "" {
		a.Evidence = value.NewID()
		_, err := tx.Exec(ctx, `INSERT INTO people.guardian_evidence(id,document,seen_on) VALUES($1,$2,$3)`, a.Evidence, a.Document, a.SeenOn)
		return peopleError("record guardian evidence", err)
	}
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.guardian_evidence WHERE id=$1)`, a.Evidence).Scan(&known); err != nil {
		return peopleError("find guardian evidence", err)
	}
	if !known {
		return application.ErrEvidence
	}
	return nil
}
