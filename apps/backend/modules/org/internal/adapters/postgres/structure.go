package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

const (
	foundationSelect  = "SELECT id,name,created_at,version FROM org.foundation "
	institutionSelect = "SELECT id,foundation_id,name,created_at,version FROM org.institution "
	unitSelect        = `SELECT u.id,u.institution_id,i.foundation_id,u.name,u.level,coalesce(u.npsn,''),coalesce(u.nsm,''),u.time_zone,u.version,f.name
 FROM org.unit u JOIN org.institution i ON i.id=u.institution_id JOIN org.foundation f ON f.id=i.foundation_id `
	replayDays = 7
)

// Structure is the console's organisation tree. Every write, its audit entry and its event share one transaction.
type Structure struct {
	Pool  *pgxpool.Pool
	Clock value.Clock
	Audit interface {
		RecordStructure(context.Context, pgx.Tx, string, value.ID, map[string]string, map[string]string) error
	}
	Created func(context.Context, pgx.Tx, domain.Summary) error
	Moved   func(context.Context, pgx.Tx, domain.Summary, value.ID) error
	Changed func(context.Context, pgx.Tx, value.ID, []string) error
	// Approvals reports whether staff may put a fee rule in force for a unit. Nil refuses.
	Approvals func(context.Context, value.ID) (bool, error)
}

func one[T any](ctx context.Context, tx pgx.Tx, query string, args ...any) (T, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		var none T
		return none, fmt.Errorf("read structure record: %w", err)
	}
	record, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return record, domain.ErrMissingNode
	}
	if err != nil {
		return record, fmt.Errorf("read structure record: %w", err)
	}
	return record, nil
}

// page reads one more record than limit, so the caller knows whether another page follows. exists names the cursor's
// record, which must still be there.
func page[T any](ctx context.Context, pool *pgxpool.Pool, exists, query string, cursor *value.ID, args ...any) ([]T, error) {
	var out []T
	err := db.InConsoleTx(ctx, pool, func(tx pgx.Tx) error {
		if cursor != nil {
			var found bool
			if err := tx.QueryRow(ctx, exists, *cursor).Scan(&found); err != nil {
				return fmt.Errorf("read page cursor: %w", err)
			}
			if !found {
				return domain.ErrCursor
			}
		}
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("list structure records: %w", err)
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[T])
		if err != nil {
			return fmt.Errorf("list structure records: %w", err)
		}
		return nil
	})
	return out, err
}

// Foundations lists by name and ID.
func (s Structure) Foundations(ctx context.Context, search string, cursor *value.ID, limit int32) ([]domain.FoundationRecord, error) {
	search = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(search))
	return page[domain.FoundationRecord](ctx, s.Pool, "SELECT EXISTS(SELECT FROM org.foundation WHERE id=$1)",
		foundationSelect+`WHERE ($1='' OR name ILIKE '%'||$1||'%')
 AND ($2::uuid IS NULL OR (name,id)>(SELECT c.name,c.id FROM org.foundation c WHERE c.id=$2))
 ORDER BY name,id LIMIT $3`, cursor, search, cursor, limit+1)
}

// Foundation reads one foundation.
func (s Structure) Foundation(ctx context.Context, id value.ID) (domain.FoundationRecord, error) {
	var out domain.FoundationRecord
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		var err error
		out, err = one[domain.FoundationRecord](ctx, tx, foundationSelect+"WHERE id=$1", id)
		return err
	})
	return out, err
}

// Institutions lists one foundation's institutions by name and ID.
func (s Structure) Institutions(ctx context.Context, foundation value.ID, cursor *value.ID, limit int32) ([]domain.InstitutionRecord, error) {
	return page[domain.InstitutionRecord](ctx, s.Pool, "SELECT EXISTS(SELECT FROM org.institution WHERE id=$1)",
		institutionSelect+`WHERE foundation_id=$1
 AND ($2::uuid IS NULL OR (name,id)>(SELECT c.name,c.id FROM org.institution c WHERE c.id=$2))
 ORDER BY name,id LIMIT $3`, cursor, foundation, cursor, limit+1)
}

// Units lists one foundation's units by level order, name and ID.
func (s Structure) Units(ctx context.Context, foundation value.ID, institution, cursor *value.ID, limit int32) ([]domain.Summary, error) {
	return page[domain.Summary](ctx, s.Pool, "SELECT EXISTS(SELECT FROM org.unit WHERE id=$1)",
		unitSelect+`WHERE i.foundation_id=$1 AND ($2::uuid IS NULL OR u.institution_id=$2)
 AND ($3::uuid IS NULL OR (array_position($4::text[],u.level),u.name,u.id)>
  (SELECT array_position($4::text[],c.level),c.name,c.id FROM org.unit c WHERE c.id=$3))
 ORDER BY array_position($4::text[],u.level),u.name,u.id LIMIT $5`, cursor, foundation, institution, cursor, domain.Levels, limit+1)
}

// createOnce runs build in a console transaction unless actor already sent this request under key; then it returns
// the first answer.
func createOnce[T any](ctx context.Context, s Structure, actor value.ID, key string, request any, build func(pgx.Tx) (T, error)) (T, bool, error) {
	var out T
	var replayed bool
	data, err := json.Marshal(request)
	if err != nil {
		return out, false, fmt.Errorf("encode request: %w", err)
	}
	digest := sha256.Sum256(fmt.Appendf(nil, "%T%s", request, data))
	err = db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "org.create:"+actor.String()+":"+key); err != nil {
			return fmt.Errorf("lock submission key: %w", err)
		}
		now := s.Clock.Now()
		if _, err := tx.Exec(ctx, "DELETE FROM org.console_idempotency WHERE created_at<=$1", now.Add(-replayDays*24*time.Hour)); err != nil {
			return fmt.Errorf("expire submission keys: %w", err)
		}
		var before, response []byte
		err := tx.QueryRow(ctx, "SELECT request_hash,response FROM org.console_idempotency WHERE actor=$1 AND key=$2", actor, key).Scan(&before, &response)
		if err == nil {
			if !bytes.Equal(before, digest[:]) {
				return domain.ErrReplay
			}
			replayed = true
			if err := json.Unmarshal(response, &out); err != nil {
				return fmt.Errorf("decode first answer: %w", err)
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read submission key: %w", err)
		}
		if out, err = build(tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO org.console_idempotency(actor,key,request_hash,response,created_at) VALUES($1,$2,$3,$4,$5)", actor, key, digest[:], out, now); err != nil {
			return fmt.Errorf("save submission key: %w", err)
		}
		return nil
	})
	return out, replayed, err
}

type (
	newFoundation  struct{ Name string }
	newInstitution struct {
		FoundationID value.ID
		Name         string
	}
)

// CreateFoundation stores a foundation at version 1.
func (s Structure) CreateFoundation(ctx context.Context, actor value.ID, key, name string) (domain.FoundationRecord, bool, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.FoundationRecord{}, false, err
	}
	return createOnce(ctx, s, actor, key, newFoundation{name}, func(tx pgx.Tx) (domain.FoundationRecord, error) {
		out, err := one[domain.FoundationRecord](ctx, tx, "INSERT INTO org.foundation(id,name,created_at) VALUES($1,$2,$3) RETURNING id,name,created_at,version", value.NewID(), name, s.Clock.Now())
		if err != nil {
			return out, err
		}
		return out, s.Audit.RecordStructure(ctx, tx, "org.foundation.create", out.ID, nil, map[string]string{"name": name})
	})
}

// CreateInstitution stores an institution under a foundation.
func (s Structure) CreateInstitution(ctx context.Context, actor value.ID, key string, foundation value.ID, name string) (domain.InstitutionRecord, bool, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.InstitutionRecord{}, false, err
	}
	return createOnce(ctx, s, actor, key, newInstitution{foundation, name}, func(tx pgx.Tx) (domain.InstitutionRecord, error) {
		if _, err := one[domain.FoundationRecord](ctx, tx, foundationSelect+"WHERE id=$1", foundation); err != nil {
			return domain.InstitutionRecord{}, missingParent(err, "foundationId", "Yayasan tidak ditemukan")
		}
		out, err := one[domain.InstitutionRecord](ctx, tx, "INSERT INTO org.institution(id,foundation_id,name,created_at) VALUES($1,$2,$3,$4) RETURNING id,foundation_id,name,created_at,version", value.NewID(), foundation, name, s.Clock.Now())
		if err != nil {
			return out, err
		}
		return out, s.Audit.RecordStructure(ctx, tx, "org.institution.create", out.ID, nil, map[string]string{"name": name, "foundationId": foundation.String()})
	})
}

func missingParent(err error, field, message string) error {
	if errors.Is(err, domain.ErrMissingNode) {
		return domain.FieldError{Field: field, Message: message}
	}
	return err
}

// RenameFoundation changes a foundation's name.
func (s Structure) RenameFoundation(ctx context.Context, id value.ID, version int32, name string) (domain.FoundationRecord, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.FoundationRecord{}, err
	}
	var out domain.FoundationRecord
	err = db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := one[domain.FoundationRecord](ctx, tx, foundationSelect+"WHERE id=$1 FOR UPDATE", id)
		if err != nil {
			return err
		}
		if before.Version != version {
			return domain.StaleError{Current: before.Version}
		}
		out, err = one[domain.FoundationRecord](ctx, tx, "UPDATE org.foundation SET name=$2,version=version+1 WHERE id=$1 RETURNING id,name,created_at,version", id, name)
		if err != nil {
			return err
		}
		return s.Audit.RecordStructure(ctx, tx, "org.foundation.update", id, map[string]string{"name": before.Name}, map[string]string{"name": name})
	})
	return out, err
}

// RenameInstitution changes an institution's name.
func (s Structure) RenameInstitution(ctx context.Context, id value.ID, version int32, name string) (domain.InstitutionRecord, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.InstitutionRecord{}, err
	}
	var out domain.InstitutionRecord
	err = db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := one[domain.InstitutionRecord](ctx, tx, institutionSelect+"WHERE id=$1 FOR UPDATE", id)
		if err != nil {
			return err
		}
		if before.Version != version {
			return domain.StaleError{Current: before.Version}
		}
		out, err = one[domain.InstitutionRecord](ctx, tx, "UPDATE org.institution SET name=$2,version=version+1 WHERE id=$1 RETURNING id,foundation_id,name,created_at,version", id, name)
		if err != nil {
			return err
		}
		return s.Audit.RecordStructure(ctx, tx, "org.institution.update", id, map[string]string{"name": before.Name}, map[string]string{"name": name})
	})
	return out, err
}

// CreateUnit stores a unit with the register checks behind its numbers and announces it.
func (s Structure) CreateUnit(ctx context.Context, actor value.ID, key string, in domain.NewUnit) (domain.Summary, bool, error) {
	name, err := domain.CleanName(in.Name)
	if err != nil {
		return domain.Summary{}, false, err
	}
	in.Name = name
	u := domain.Summary{ID: value.NewID(), InstitutionID: in.InstitutionID, Name: in.Name, Level: in.Level, NPSN: in.NPSN, NSM: in.NSM, TimeZone: in.TimeZone}
	numbers, err := domain.Identify(domain.Summary{}, u, in.Checks, value.DayOf(s.Clock.Now()))
	if err != nil {
		return domain.Summary{}, false, err
	}
	return createOnce(ctx, s, actor, key, in, func(tx pgx.Tx) (domain.Summary, error) {
		if _, err := one[domain.InstitutionRecord](ctx, tx, institutionSelect+"WHERE id=$1", in.InstitutionID); err != nil {
			return u, missingParent(err, "institutionId", "Lembaga tidak ditemukan")
		}
		if _, err := tx.Exec(ctx, `INSERT INTO org.unit(id,institution_id,name,level,npsn,nsm,time_zone,created_at)
 VALUES($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7,$8)`, u.ID, u.InstitutionID, u.Name, u.Level, u.NPSN, u.NSM, u.TimeZone, s.Clock.Now()); err != nil {
			return u, numberTaken(err)
		}
		out, err := one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1", u.ID)
		if err != nil {
			return out, err
		}
		if err := s.keepNumbers(ctx, tx, actor, u.ID, numbers); err != nil {
			return out, err
		}
		if err := s.Created(ctx, tx, out); err != nil {
			return out, err
		}
		return out, s.Audit.RecordStructure(ctx, tx, "org.unit.create", u.ID, nil, map[string]string{"name": u.Name, "institutionId": u.InstitutionID.String(), "level": u.Level, "npsn": u.NPSN, "nsm": u.NSM})
	})
}

func (s Structure) keepNumbers(ctx context.Context, tx pgx.Tx, actor, unit value.ID, numbers []domain.NumberChange) error {
	for _, n := range numbers {
		if _, err := tx.Exec(ctx, `INSERT INTO org.unit_identifier_history(id,unit_id,namespace,previous_value,current_value,reviewed_unit_type,checked_on,actor,evidence_ref,recorded_at)
 VALUES($1,$2,$3,nullif($4,''),nullif($5,''),$6,$7,$8,$9,$10)`, value.NewID(), unit, n.Namespace, n.Before, n.After, n.UnitType, n.CheckedOn, actor, n.Evidence, s.Clock.Now()); err != nil {
			return fmt.Errorf("keep school number history: %w", err)
		}
	}
	return nil
}

func numberTaken(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && (pg.ConstraintName == "unit_npsn_key" || pg.ConstraintName == "unit_nsm_key") {
		return domain.ErrNumberTaken
	}
	return fmt.Errorf("save unit: %w", err)
}

func lockedUnit(ctx context.Context, tx pgx.Tx, id value.ID, version int32) (domain.Summary, error) {
	before, err := one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1 FOR UPDATE OF u", id)
	if err == nil && before.Version != version {
		err = domain.StaleError{Current: before.Version}
	}
	return before, err
}

// ChangeIdentity edits a unit's name and official numbers.
func (s Structure) ChangeIdentity(ctx context.Context, actor, id value.ID, version int32, c domain.IdentityChange) (domain.Summary, error) {
	var out domain.Summary
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := lockedUnit(ctx, tx, id, version)
		if err != nil {
			return err
		}
		next, numbers, err := c.Apply(before, value.DayOf(s.Clock.Now()))
		if err != nil {
			return err
		}
		fields := make([]string, 0, 1+len(numbers))
		if next.Name != before.Name {
			fields = append(fields, "name")
		}
		for _, n := range numbers {
			fields = append(fields, n.Namespace)
		}
		if len(fields) == 0 {
			out = before
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE org.unit SET name=$2,npsn=nullif($3,''),nsm=nullif($4,''),version=version+1 WHERE id=$1", id, next.Name, next.NPSN, next.NSM); err != nil {
			return numberTaken(err)
		}
		if err := s.keepNumbers(ctx, tx, actor, id, numbers); err != nil {
			return err
		}
		if out, err = one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1", id); err != nil {
			return err
		}
		if err := s.Changed(ctx, tx, id, fields); err != nil {
			return err
		}
		return s.Audit.RecordStructure(ctx, tx, "org.unit_identity.update", id,
			map[string]string{"name": before.Name, "npsn": before.NPSN, "nsm": before.NSM},
			map[string]string{"name": out.Name, "npsn": out.NPSN, "nsm": out.NSM})
	})
	return out, err
}

// MoveUnit puts a unit under another institution of its foundation.
func (s Structure) MoveUnit(ctx context.Context, id value.ID, version int32, institution value.ID) (domain.Summary, error) {
	var out domain.Summary
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		before, err := lockedUnit(ctx, tx, id, version)
		if err != nil {
			return err
		}
		target, err := one[domain.InstitutionRecord](ctx, tx, institutionSelect+"WHERE id=$1", institution)
		if err != nil {
			return missingParent(err, "institutionId", "Lembaga tidak ditemukan")
		}
		if target.FoundationID != before.FoundationID {
			return domain.ErrAcrossFoundation
		}
		if target.ID == before.InstitutionID {
			out = before
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE org.unit SET institution_id=$2,version=version+1 WHERE id=$1", id, institution); err != nil {
			return fmt.Errorf("move unit: %w", err)
		}
		if out, err = one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1", id); err != nil {
			return err
		}
		if err := s.Moved(ctx, tx, out, before.InstitutionID); err != nil {
			return err
		}
		return s.Audit.RecordStructure(ctx, tx, "org.unit.move", id,
			map[string]string{"institutionId": before.InstitutionID.String()}, map[string]string{"institutionId": institution.String()})
	})
	return out, err
}
