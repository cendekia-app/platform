package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

var _ application.CustomStore = (*StudentStore)(nil)

func customPurpose(unit value.ID, r application.CustomRecord) string {
	return "custom." + r.Entity + ":" + unit.String() + ":" + r.ID.String()
}

func (v *Vault) openCustom(version int16, ciphertext []byte, unit value.ID, r application.CustomRecord) (application.CustomAnswers, error) {
	var out application.CustomAnswers
	plain, err := v.open(version, ciphertext, customPurpose(unit, r))
	if err != nil {
		return out, err
	}
	if json.Unmarshal([]byte(plain), &out) != nil {
		return out, errors.New("people: unreadable custom answers") // the cause could quote an answer
	}
	return out, nil
}

// findRecord answers domain.ErrNotFound for somebody the unit does not know, and refuses a change to a student who left.
func findRecord(ctx context.Context, tx pgx.Tx, unit value.ID, r application.CustomRecord, write bool) error {
	var status string
	var err error
	switch r.Entity {
	case "student":
		err = tx.QueryRow(ctx, `SELECT status FROM people.student WHERE unit_id=$1 AND id=$2`, unit, r.ID).Scan(&status)
		if err == nil && write {
			return domain.Student{Status: domain.StudentStatus(status)}.Writable()
		}
	case "guardian":
		err = tx.QueryRow(ctx, `SELECT 'linked' FROM people.guardian_link WHERE unit_id=$1 AND guardian_id=$2 AND ended_at IS NULL LIMIT 1`, unit, r.ID).Scan(&status)
	case "staff":
		err = tx.QueryRow(ctx, `SELECT 'assigned' FROM people.staff_assignment WHERE unit_id=$1 AND staff_id=$2 LIMIT 1`, unit, r.ID).Scan(&status)
	default:
		return domain.ErrNotFound
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("find %s: %w", r.Entity, err)
	}
	return nil
}

func (s *StudentStore) customIn(ctx context.Context, tx pgx.Tx, unit value.ID, r application.CustomRecord, lock string) (application.CustomAnswers, error) {
	var ciphertext []byte
	var key int16
	var version int32
	err := tx.QueryRow(ctx, `SELECT ciphertext,key_version,version FROM people.custom_answers WHERE unit_id=$1 AND entity=$2 AND record_id=$3`+lock, unit, r.Entity, r.ID).Scan(&ciphertext, &key, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.CustomAnswers{Version: 1}, nil
	}
	if err != nil {
		return application.CustomAnswers{}, fmt.Errorf("read custom answers: %w", err)
	}
	out, err := s.Vault.openCustom(key, ciphertext, unit, r)
	out.Version = version
	return out, err
}

func (s *StudentStore) CustomAnswersOf(ctx context.Context, r application.CustomRecord) (out application.CustomAnswers, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		if err := findRecord(ctx, tx, unit, r, false); err != nil {
			return err
		}
		out, err = s.customIn(ctx, tx, unit, r, "")
		return err
	})
	return out, err
}

func (s *StudentStore) SaveCustomAnswers(ctx context.Context, r application.CustomRecord, version int32, change func(application.CustomAnswers) (application.CustomAnswers, error), now time.Time) (out application.CustomAnswers, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		if err := findRecord(ctx, tx, unit, r, true); err != nil {
			return err
		}
		stored, err := s.customIn(ctx, tx, unit, r, " FOR UPDATE")
		if err != nil {
			return err
		}
		if stored.Version != version {
			return domain.ErrVersionMismatch
		}
		if out, err = change(stored); err != nil {
			return err
		}
		plain, err := json.Marshal(out)
		if err != nil {
			return errors.New("people: custom answers cannot be written")
		}
		ciphertext, err := s.Vault.encrypt(plain, []byte(customPurpose(unit, r)))
		if err != nil {
			return err
		}
		out.Version = version + 1
		// Two people filling in the same new record: the second finds a row it has not read.
		tag, err := tx.Exec(ctx, `INSERT INTO people.custom_answers AS o (unit_id,entity,record_id,ciphertext,key_version,version,saved_at) VALUES ($1,$2,$3,$4,1,$5,$6)
 ON CONFLICT (unit_id,entity,record_id) DO UPDATE SET ciphertext=excluded.ciphertext,key_version=1,version=excluded.version,saved_at=excluded.saved_at WHERE o.version=$5-1`, unit, r.Entity, r.ID, ciphertext, out.Version, now)
		if err != nil {
			return fmt.Errorf("save custom answers: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrVersionMismatch
		}
		return s.audit.Record(ctx, tx, application.AuditEntry{Permission: "people." + r.Entity + ".update", TargetID: r.ID, Changes: []domain.Change{{Field: "customFields", New: changedKeys(stored.Answers, out.Answers)}}})
	})
	return out, err
}

// changedKeys names what changed without quoting an answer.
func changedKeys(before, after map[string]string) string {
	every := maps.Clone(after)
	maps.Copy(every, before)
	var out []string
	for _, key := range slices.Sorted(maps.Keys(every)) {
		if before[key] != after[key] {
			out = append(out, key)
		}
	}
	return strings.Join(out, ", ")
}

// openCustomRow turns sealed answers into lines the school can read.
func (v *Vault) openCustomRow(_ context.Context, row []any) error {
	entity, _ := row[0].(string)
	record, err := rowID(row[1])
	if err != nil {
		return err
	}
	unit, err := rowID(row[4])
	if err != nil {
		return err
	}
	text, err := v.openCell(row[2], customPurpose(unit, application.CustomRecord{Entity: entity, ID: record}))
	if err != nil {
		return err
	}
	var answers application.CustomAnswers
	if plain, _ := text.(string); json.Unmarshal([]byte(plain), &answers) != nil {
		return errors.New("people: unreadable custom answers")
	}
	row[0], row[2] = map[string]string{"student": "Siswa", "guardian": "Wali", "staff": "Pegawai"}[entity], strings.Join(answers.Text, "\n")
	return nil
}
