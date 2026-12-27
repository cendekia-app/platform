package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func guardianErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "guardian_foundation_id_nik_digest_key":
			return application.ErrGuardianExists
		case "guardian_link_active":
			return application.ErrGuardianLinked
		}
	}
	return err
}

func (s *StudentStore) FindGuardian(ctx context.Context, id value.ID, now time.Time) (g application.Guardian, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		var e error
		g, e = s.guardian(ctx, tx, id, now)
		return e
	})
	return g, err
}

const pinStatus = `CASE WHEN p.locked_until>$2 THEN 'locked' WHEN p.guardian_id IS NULL THEN 'not_set' ELSE 'active' END`

func (s *StudentStore) guardian(ctx context.Context, tx pgx.Tx, id value.ID, now time.Time) (application.Guardian, error) {
	g := application.Guardian{ID: id}
	var phone, email []byte
	var tail string
	err := tx.QueryRow(ctx, `SELECT g.full_name,g.version,coalesce(g.nik_last_four,''),g.phone_ciphertext,g.email_ciphertext,`+pinStatus+`,p.locked_until
 FROM people.guardian g LEFT JOIN people.guardian_pin p ON p.guardian_id=g.id WHERE g.id=$1`, id, now).Scan(&g.Name, &g.Version, &tail, &phone, &email, &g.PINStatus, &g.LockedUntil)
	if err != nil {
		return g, guardianErr(err)
	}
	if tail != "" {
		g.MaskedNIK = domain.MaskNIK("000000000000" + tail)
	}
	if phone != nil {
		g.Phone, err = s.Vault.open(1, phone, "guardian.phone:"+id.String())
		if err != nil {
			return g, err
		}
	}
	if email != nil {
		g.Email, err = s.Vault.open(1, email, "guardian.email:"+id.String())
		if err != nil {
			return g, err
		}
	}
	if g.PINStatus != "locked" {
		g.LockedUntil = nil
	}
	g.Links, err = links(ctx, tx, nil, &id, false, value.DayOf(now))
	for range g.Links {
		g.Count++
	}
	return g, err
}

func (s *StudentStore) ListGuardians(ctx context.Context, f application.GuardianFilter, now time.Time) ([]application.Guardian, string, error) {
	c, err := readCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	var out []application.Guardian
	var next string
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		rows, err := tx.Query(ctx, `SELECT g.id,g.full_name,g.version,`+pinStatus+`,
 (SELECT count(*) FROM people.guardian_link l WHERE l.guardian_id=g.id AND l.ended_at IS NULL)
 FROM people.guardian g LEFT JOIN people.guardian_pin p ON p.guardian_id=g.id
 WHERE starts_with(g.name_key,$1) AND (g.name_key,g.id)>($3,$4)
 AND (NOT $6 OR EXISTS(SELECT 1 FROM people.guardian_link l JOIN people.student s ON s.id=l.student_id AND s.status='active'
  LEFT JOIN LATERAL (SELECT * FROM people.guardian_authority WHERE link_id=l.id ORDER BY revision DESC LIMIT 1) a ON true
  WHERE l.guardian_id=g.id AND l.ended_at IS NULL
  AND (a.id IS NULL OR a.revokes_id IS NOT NULL OR a.valid_from>$7 OR a.valid_until<=$7)))
 ORDER BY g.name_key,g.id LIMIT $5`, domain.NameKey(f.Name), now, c.Key, c.ID, f.Limit+1, f.Unverified, value.DayOf(now))
		if err != nil {
			return peopleError("list guardians", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(out) == int(f.Limit) {
				last := out[len(out)-1]
				next = writeCursor(cursor{Key: domain.NameKey(last.Name), ID: last.ID})
				break
			}
			var g application.Guardian
			if err := rows.Scan(&g.ID, &g.Name, &g.Version, &g.PINStatus, &g.Count); err != nil {
				return peopleError("list guardians", err)
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	return out, next, err
}

func (s *StudentStore) guardianAttempt(ctx context.Context, now time.Time) error {
	return NewStaffStore(s).Attempt(ctx, application.Attempts{Subject: subject(ctx), Since: now.Add(-time.Hour), PerSubject: 30, PerUnit: 200}, true, true)
}

func (s *StudentStore) MatchGuardians(ctx context.Context, nik, phone string, now time.Time) ([]application.Match, error) {
	if err := s.matchAttempt(ctx, now); err != nil {
		return nil, err
	}
	var n, p []byte
	var err error
	if nik != "" {
		n, err = s.Vault.Digest("guardian.nik:" + nik)
	} else {
		p, err = s.Vault.Digest("guardian.phone:" + phone)
	}
	if err != nil {
		return nil, err
	}
	var matches []application.Match
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		rows, err := tx.Query(ctx, `SELECT id,full_name,linked FROM people.match_guardian($1,$2)`, n, p)
		if err != nil {
			return peopleError("match guardians", err)
		}
		type row struct {
			ID     value.ID
			Name   string
			Linked bool
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
		if err != nil {
			return peopleError("match guardians", err)
		}
		if len(found) == 0 {
			return application.ErrGuardianMatch
		}
		for _, r := range found {
			var raw [32]byte
			rand.Read(raw[:])
			m := application.Match{Target: r.ID, Name: domain.MaskName(r.Name), Token: base64.RawURLEncoding.EncodeToString(raw[:])}
			if r.Linked {
				m.ID = &r.ID
			}
			digest := sha256.Sum256([]byte(m.Token))
			_, err = tx.Exec(ctx, `INSERT INTO people.guardian_match(token_digest,subject,guardian_id,expires_at) VALUES($1,$2,$3,$4)`, digest[:], subject(ctx), r.ID, now.Add(15*time.Minute))
			if err != nil {
				return peopleError("match guardians", err)
			}
			matches = append(matches, m)
		}
		return nil
	})
	return matches, err
}

func (s *StudentStore) sealGuardian(field string, id value.ID, plain *string) (sealed, error) {
	if plain == nil || *plain == "" {
		return sealed{}, nil
	}
	label := "guardian." + field + ":"
	return s.Vault.sealStaff(label, label+id.String(), *plain)
}

func (s *StudentStore) EditGuardian(ctx context.Context, in application.GuardianEdit, now time.Time) (g application.Guardian, err error) {
	create := in.Version == 0
	asked := in
	if create {
		in.ID = value.NewID()
	}
	if in.NIK != nil || in.Phone != nil {
		if err = s.guardianAttempt(ctx, now); err != nil {
			return g, err
		}
	}
	if in.Name != nil && domain.NameKey(*in.Name) == "" {
		return g, &domain.FieldError{Location: "body.fullName", Message: "Isi nama lengkap"}
	}
	tail, err := guardianTail(in.NIK)
	if err != nil {
		return g, err
	}
	nik, err := s.sealGuardian("nik", in.ID, in.NIK)
	if err != nil {
		return g, err
	}
	phone, err := s.sealGuardian("phone", in.ID, in.Phone)
	if err != nil {
		return g, err
	}
	email, err := s.sealGuardian("email", in.ID, in.Email)
	if err != nil {
		return g, err
	}
	err = guardianWrite(ctx, s, in.Key, asked, &g, func(tx pgx.Tx, unit value.ID) (value.ID, error) {
		action := "people.guardian.update"
		if create {
			action = "people.guardian.create"
		}
		if e := saveGuardian(ctx, tx, unit, in, now, nik, phone, email, tail); e != nil {
			return in.ID, e
		}
		if e := s.audit.Record(ctx, tx, application.AuditEntry{Permission: action, TargetID: in.ID}); e != nil {
			return in.ID, e
		}
		var e error
		g, e = s.guardian(ctx, tx, in.ID, now)
		return in.ID, e
	})
	return g, err
}

func checkDuplicate(ctx context.Context, tx pgx.Tx, in application.GuardianEdit, nik, phone sealed) error {
	if !in.Acknowledge && phone.digest != nil {
		var hasNIK, hasPhone bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.match_guardian($1,NULL)),EXISTS(SELECT 1 FROM people.match_guardian(NULL,$2))`, nik.digest, phone.digest).Scan(&hasNIK, &hasPhone); e != nil {
			return peopleError("edit guardian", e)
		}
		if hasNIK {
			return application.ErrGuardianExists
		}
		if hasPhone {
			return application.ErrGuardianDuplicate
		}
	}
	return nil
}
func saveGuardian(ctx context.Context, tx pgx.Tx, unit value.ID, in application.GuardianEdit, now time.Time, nik, phone, email sealed, tail string) error {
	if in.Version == 0 {
		if err := checkDuplicate(ctx, tx, in, nik, phone); err != nil {
			return err
		}
		_, e := tx.Exec(ctx, `INSERT INTO people.guardian(id,full_name,name_key,nik_ciphertext,nik_digest,nik_last_four,phone_ciphertext,phone_digest,email_ciphertext) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, in.ID, *in.Name, domain.NameKey(*in.Name), nik.ciphertext, nik.digest, nilIfEmpty(tail), phone.ciphertext, phone.digest, email.ciphertext)
		if e != nil {
			return guardianErr(e)
		}
		in.First.Guardian = in.ID
		if _, e := editLink(ctx, tx, unit, in.First, now, true); e != nil {
			return e
		}
	} else {
		var current int32
		if e := tx.QueryRow(ctx, `SELECT version FROM people.guardian WHERE id=$1 FOR UPDATE`, in.ID).Scan(&current); e != nil {
			return guardianErr(e)
		}
		if current != in.Version {
			return domain.ErrVersionMismatch
		}
		var nameKey *string
		if in.Name != nil {
			k := domain.NameKey(*in.Name)
			nameKey = &k
		}
		_, e := tx.Exec(ctx, `UPDATE people.guardian SET full_name=coalesce($2,full_name),name_key=coalesce($3,name_key),
 nik_ciphertext=CASE WHEN $4 THEN $5 ELSE nik_ciphertext END,nik_digest=CASE WHEN $4 THEN $6 ELSE nik_digest END,
 nik_last_four=CASE WHEN $4 THEN $7 ELSE nik_last_four END,phone_ciphertext=CASE WHEN $8 THEN $9 ELSE phone_ciphertext END,
 phone_digest=CASE WHEN $8 THEN $10 ELSE phone_digest END,email_ciphertext=CASE WHEN $11 THEN $12 ELSE email_ciphertext END,
 version=version+1 WHERE id=$1`, in.ID, in.Name, nameKey, in.NIK != nil, nik.ciphertext, nik.digest, nilIfEmpty(tail), in.Phone != nil, phone.ciphertext, phone.digest, in.Email != nil, email.ciphertext)
		if e != nil {
			return guardianErr(e)
		}
	}
	return nil
}

func guardianTail(raw *string) (string, error) {
	if raw == nil || *raw == "" {
		return "", nil
	}
	n, e := domain.NIK(*raw, "body.nik")
	if e != nil {
		return "", e
	}
	return n[len(n)-4:], nil
}

func (s *StudentStore) matchAttempt(ctx context.Context, now time.Time) error {
	actor, err := s.Vault.Digest("guardian.match:" + subject(ctx))
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		// A subject can work at several schools. Serialize their attempts across all of them.
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(encode($1::bytea,'hex'),0))`, actor); e != nil {
			return peopleError("lock guardian matches", e)
		}
		// Retain the per-school ceiling as well as the rolling subject limit.
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('people.guardian_match:' || $1::text,0))`, unit); e != nil {
			return peopleError("lock unit guardian matches", e)
		}
		var seconds int
		if e := tx.QueryRow(ctx, `SELECT least(3600,greatest(0,people.guardian_match_wait($1,$2),
 (SELECT ceil(extract(epoch FROM created_at + interval '1 hour' - $2::timestamptz))::integer
 FROM people.guardian_match_attempt WHERE unit_id=tenancy.current_unit() AND created_at>$2::timestamptz-interval '1 hour'
 ORDER BY created_at DESC OFFSET 199 LIMIT 1)))`, actor, now).Scan(&seconds); e != nil {
			return peopleError("count guardian matches", e)
		}
		if seconds > 0 {
			return &application.MatchLimit{Seconds: seconds}
		}
		_, e := tx.Exec(ctx, `INSERT INTO people.guardian_match_attempt(id,subject_digest,created_at) VALUES ($1,$2,$3)`, value.NewID(), actor, now)
		if e != nil {
			return peopleError("record guardian match", e)
		}
		return nil
	})
}
