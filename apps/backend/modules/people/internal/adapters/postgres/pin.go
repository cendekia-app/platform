package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func publishPeople(ctx context.Context, tx pgx.Tx, unit value.ID, at time.Time, name string, payload any) error {
	e, err := event.New("people."+name, unit, at, payload)
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "people", e)
}

type pinSubmission struct {
	Guardian                         value.ID
	PIN, Confirmation, IdentityCheck string
}

func (s *StudentStore) SetPIN(ctx context.Context, id value.ID, key, pin, confirmation, check string, now time.Time) (application.PINReceipt, error) {
	out := application.PINReceipt{Guardian: id, SetAt: now}
	command := pinSubmission{id, pin, confirmation, check}
	err := guardianWrite(ctx, s, key, command, &out, func(tx pgx.Tx, unit value.ID) (value.ID, error) {
		return id, s.writePIN(ctx, tx, unit, id, pin, confirmation, check, now)
	})
	return out, err
}

func (s *StudentStore) writePIN(ctx context.Context, tx pgx.Tx, unit, id value.ID, pin, confirmation, check string, now time.Time) error {
	if pin != confirmation {
		return application.ErrPINMismatch
	}
	if !domain.ValidPIN(pin) {
		return application.ErrWeakPIN
	}
	if s.Vault == nil || s.Vault.current == 0 {
		return application.ErrUnavailable
	}
	version := s.Vault.current
	hash := HashPIN(pin, s.Vault.peppers[version])
	var found bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.guardian WHERE id=$1)`, id).Scan(&found); err != nil {
		return peopleError("set pin", err)
	}
	if !found {
		return domain.ErrNotFound
	}
	action := "people.guardian.set_pin"
	if check == "" {
		tag, err := tx.Exec(ctx, `INSERT INTO people.guardian_pin(guardian_id,pin_hash,pepper_version,set_at) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, id, hash, version, now)
		if err != nil {
			return peopleError("set pin", err)
		}
		if tag.RowsAffected() == 0 {
			return application.ErrPINExists
		}
	} else {
		action = "people.guardian.reset_pin"
		tag, err := tx.Exec(ctx, `UPDATE people.guardian_pin SET unit_id=tenancy.current_unit(),pin_hash=$2,pepper_version=$3,set_at=$4,failed_attempts=0,locked_until=NULL,version=version+1 WHERE guardian_id=$1`, id, hash, version, now)
		if err != nil {
			return peopleError("set pin", err)
		}
		if tag.RowsAffected() == 0 {
			return application.ErrNoPIN
		}
		if err := publishPeople(ctx, tx, unit, now, "guardian_pin_reset", map[string]any{"guardianId": id, "unitId": unit, "identityCheck": check}); err != nil {
			return err
		}
	}
	return s.audit.Record(ctx, tx, application.AuditEntry{Permission: action, TargetID: id, Changes: []domain.Change{{Field: "identityCheck", New: check}}})
}

type PINResult struct {
	Left    int32
	Locked  *time.Time
	Correct bool
}

type pinRecord struct {
	hash    string
	pepper  int16
	failed  int32
	until   *time.Time
	version int64
}

// VerifyPIN uses a separate transaction for attempts, including failed checks.
// Hold the guardian row from lookup through the attempt update. Concurrent
// attempts and resets wait before expensive password verification starts.
func (s *StudentStore) VerifyPIN(ctx context.Context, id value.ID, pin, purpose string, now time.Time) (PINResult, error) {
	return s.verifyPIN(ctx, id, pin, purpose, now, CheckPIN)
}

type pinCheck func(string, string, [32]byte) bool

func (s *StudentStore) verifyPIN(ctx context.Context, id value.ID, pin, purpose string, now time.Time, check pinCheck) (PINResult, error) {
	var result PINResult
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		var p pinRecord

		err := tx.QueryRow(ctx, `SELECT pin_hash,pepper_version,failed_attempts,locked_until,version FROM people.guardian_pin WHERE guardian_id=$1 FOR UPDATE`, id).Scan(&p.hash, &p.pepper, &p.failed, &p.until, &p.version)
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.guardian WHERE id=$1)`, id).Scan(&exists); err != nil {
				return peopleError("verify pin", err)
			}
			if !exists {
				return domain.ErrNotFound
			}
			return application.ErrNoPIN
		}
		if err != nil {
			return peopleError("verify pin", err)
		}
		var outcome string
		result, outcome, err = s.comparePIN(&p, pin, now, check)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE people.guardian_pin SET failed_attempts=$3,locked_until=$4,pin_hash=$5,pepper_version=$6,version=version+1 WHERE guardian_id=$1 AND version=$2`, id, p.version, p.failed, result.Locked, p.hash, p.pepper)
		if err != nil {
			return peopleError("verify pin", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrVersionMismatch
		}
		if result.Locked != nil && outcome == "incorrect" {
			if err := publishPeople(ctx, tx, unit, now, "guardian_pin_locked", map[string]any{"guardianId": id, "unitId": unit, "lockedUntil": result.Locked}); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO people.guardian_pin_attempt(id,guardian_id,actor,purpose,outcome,attempted_at) VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), id, subject(ctx), purpose, outcome, now)
		return peopleError("verify pin", err)
	})
	if err != nil {
		return PINResult{}, err
	}
	return result, nil
}

func (s *StudentStore) comparePIN(p *pinRecord, pin string, now time.Time, check pinCheck) (PINResult, string, error) {
	if p.until != nil && p.until.After(now) {
		return PINResult{Locked: p.until}, "locked", nil
	}
	pepper, ok := s.Vault.peppers[p.pepper]
	if !ok {
		return PINResult{}, "", application.ErrUnavailable
	}
	if check(p.hash, pin, pepper) {
		p.failed = 0
		if p.pepper != s.Vault.current {
			p.pepper = s.Vault.current
			p.hash = HashPIN(pin, s.Vault.peppers[p.pepper])
		}
		return PINResult{Correct: true}, "success", nil
	}
	p.failed++
	if p.failed == 5 {
		p.failed = 0
		until := now.Add(30 * time.Minute)
		return PINResult{Locked: &until}, "incorrect", nil
	}
	return PINResult{Left: 5 - p.failed}, "incorrect", nil
}
