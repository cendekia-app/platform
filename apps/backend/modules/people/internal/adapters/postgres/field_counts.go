package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type FieldCounts struct {
	ActiveStudents, StudentsWithNISN                  int32
	StudentsWithGuardian, StudentsWithPrimaryGuardian int32
	Guardians, GuardiansWithContact                   int32
}

func (s *StudentStore) FieldCounts(ctx context.Context) (counts FieldCounts, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		e := tx.QueryRow(ctx, `WITH linked AS (
 SELECT student_id,bool_or(is_primary) AS has_primary FROM people.guardian_link
 WHERE unit_id=$1 AND ended_at IS NULL GROUP BY student_id
 ), contacts AS (
 SELECT count(*) AS total,count(*) FILTER (WHERE phone_ciphertext IS NOT NULL OR email_ciphertext IS NOT NULL) AS reachable
 FROM people.guardian
 )
 SELECT count(*),count(s.nisn),count(l.student_id),count(*) FILTER (WHERE l.has_primary),
 (SELECT total FROM contacts),(SELECT reachable FROM contacts)
 FROM people.student s LEFT JOIN linked l ON l.student_id=s.id
 WHERE s.unit_id=$1 AND s.status='active'`, unit).Scan(&counts.ActiveStudents, &counts.StudentsWithNISN, &counts.StudentsWithGuardian, &counts.StudentsWithPrimaryGuardian, &counts.Guardians, &counts.GuardiansWithContact)
		if e != nil {
			return fmt.Errorf("read student and guardian counts: %w", e)
		}
		return nil
	})
	return
}
