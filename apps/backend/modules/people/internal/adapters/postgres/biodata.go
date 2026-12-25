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

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

var _ application.BiodataStore = (*StudentStore)(nil)

func biodataPurpose(unit, student value.ID, part string) string {
	return "student.biodata." + part + ":" + unit.String() + ":" + student.String()
}

func (v *Vault) openBiodata(version int16, ciphertext []byte, unit, student value.ID, part string) (map[string]string, error) {
	plain, err := v.open(version, ciphertext, biodataPurpose(unit, student, part))
	if err != nil {
		return nil, err
	}
	var out map[string]string
	if json.Unmarshal([]byte(plain), &out) != nil {
		return nil, errors.New("people: unreadable biodata") // the cause could quote an answer
	}
	return out, nil
}

func (s *StudentStore) BiodataOf(ctx context.Context, student value.ID, parts []string) (out []application.BiodataAnswers, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		var here bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM people.student WHERE unit_id=$1 AND id=$2)`, unit, student).Scan(&here); err != nil {
			return fmt.Errorf("find student: %w", err)
		}
		if !here {
			return domain.ErrNotFound
		}
		rows, err := tx.Query(ctx, `SELECT part,ciphertext,key_version,version FROM people.student_biodata WHERE unit_id=$1 AND student_id=$2 AND part=ANY($3)`, unit, student, parts)
		if err != nil {
			return fmt.Errorf("read biodata: %w", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (application.BiodataAnswers, error) {
			var b application.BiodataAnswers
			var ciphertext []byte
			var key int16
			if err := row.Scan(&b.Part, &ciphertext, &key, &b.Version); err != nil {
				return b, fmt.Errorf("read biodata: %w", err)
			}
			b.Answers, err = s.Vault.openBiodata(key, ciphertext, unit, student, b.Part)
			return b, err
		})
		return err
	})
	return out, err
}

func (s *StudentStore) SaveBiodata(ctx context.Context, student value.ID, b application.BiodataAnswers, permission string, now time.Time) (out application.BiodataAnswers, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		out, err = s.saveBiodataIn(ctx, tx, unit, student, b, permission, now)
		return err
	})
	return out, err
}

func (s *StudentStore) saveBiodataIn(ctx context.Context, tx pgx.Tx, unit, student value.ID, b application.BiodataAnswers, permission string, now time.Time) (application.BiodataAnswers, error) {
	plain, err := json.Marshal(b.Answers)
	if err != nil {
		return b, errors.New("people: biodata cannot be written")
	}
	// Locking the student puts two savers of a new part one after the other.
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM people.student WHERE unit_id=$1 AND id=$2 FOR UPDATE`, unit, student).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, domain.ErrNotFound
	}
	if err != nil {
		return b, fmt.Errorf("find student: %w", err)
	}
	if err := (domain.Student{Status: domain.StudentStatus(status)}).Writable(); err != nil {
		return b, err
	}
	ciphertext, err := s.Vault.encrypt(plain, []byte(biodataPurpose(unit, student, b.Part)))
	if err != nil {
		return b, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO people.student_biodata AS o (unit_id,student_id,part,ciphertext,key_version,version,saved_at)
 SELECT $1,$2,$3,$4,1,2,$6 WHERE $5=1 AND NOT EXISTS (SELECT FROM people.student_biodata WHERE unit_id=$1 AND student_id=$2 AND part=$3)`, unit, student, b.Part, ciphertext, b.Version, now)
	if err == nil && tag.RowsAffected() == 0 {
		tag, err = tx.Exec(ctx, `UPDATE people.student_biodata SET ciphertext=$4,key_version=1,version=version+1,saved_at=$6 WHERE unit_id=$1 AND student_id=$2 AND part=$3 AND version=$5`, unit, student, b.Part, ciphertext, b.Version, now)
	}
	if err != nil {
		return b, fmt.Errorf("save biodata: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return b, domain.ErrVersionMismatch
	}
	b.Version++
	return b, s.audit.Record(ctx, tx, application.AuditEntry{Permission: permission, TargetID: student, Changes: []domain.Change{{Field: "part", New: b.Part}}})
}

// admitBiodata keeps what the family wrote for a new student.
func (s *StudentStore) admitBiodata(ctx context.Context, tx pgx.Tx, student value.ID, parts map[string]map[string]string, now time.Time) error {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return application.ErrUnavailable
	}
	for _, part := range slices.Sorted(maps.Keys(parts)) {
		b, permission, err := application.BiodataAnswers{Part: part, Answers: parts[part], Version: 1}.Checked()
		if err != nil {
			return fmt.Errorf("check biodata of an applicant: %w", err)
		}
		if len(b.Answers) == 0 {
			continue
		}
		if _, err := s.saveBiodataIn(ctx, tx, scope.Unit, student, b, permission, now); err != nil {
			return err
		}
	}
	return nil
}

// openBiodataRow turns a sealed part into lines the school can read. A NIK or family card leaves with its last four digits.
func (v *Vault) openBiodataRow(_ context.Context, row []any) error {
	unit, err := rowID(row[4])
	if err != nil {
		return err
	}
	student, err := rowID(row[0])
	if err != nil {
		return err
	}
	key, _ := row[1].(string)
	part, ok := domain.FindBiodataPart(key)
	if !ok {
		return errors.New("people: unknown biodata part")
	}
	text, err := v.openCell(row[2], biodataPurpose(unit, student, key))
	if err != nil {
		return err
	}
	answers := map[string]string{}
	if plain, _ := text.(string); json.Unmarshal([]byte(plain), &answers) != nil {
		return errors.New("people: unreadable biodata")
	}
	row[1], row[2] = part.Label, strings.Join(part.Lines(answers), "\n")
	return nil
}
