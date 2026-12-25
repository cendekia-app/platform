package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

// Leavers reads students of the unit with the named guardian, or with the primary one when guardian is zero.
func (s *StudentStore) Leavers(ctx context.Context, ids []value.ID, guardian value.ID) (map[value.ID]application.Leaver, error) {
	out := make(map[value.ID]application.Leaver, len(ids))
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		rows, err := tx.Query(ctx, `SELECT s.id,s.status='active',s.full_name,s.gender,coalesce(s.birth_place,''),coalesce(s.nisn,''),s.birth_date,g.id,coalesce(g.full_name,''),coalesce(l.relationship,''),g.phone_ciphertext
 FROM people.student s
 LEFT JOIN people.guardian_link l ON l.unit_id=s.unit_id AND l.student_id=s.id AND l.ended_at IS NULL AND (l.guardian_id=$3 OR $3='00000000-0000-0000-0000-000000000000' AND l.is_primary)
 LEFT JOIN people.guardian g ON g.id=l.guardian_id
 WHERE s.unit_id=$1 AND s.id=ANY($2)`, unit, ids, guardian)
		if err != nil {
			return fmt.Errorf("read leavers: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id value.ID
			var who *value.ID
			var phone []byte
			var l application.Leaver
			if err := rows.Scan(&id, &l.Active, &l.Name, &l.Gender, &l.BirthPlace, &l.NISN, &l.BornOn, &who, &l.Guardian, &l.Relationship, &phone); err != nil {
				return fmt.Errorf("scan leaver: %w", err)
			}
			if phone != nil && who != nil {
				if l.Phone, err = s.Vault.open(1, phone, "guardian.phone:"+who.String()); err != nil {
					return err
				}
			}
			out[id] = l
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read leavers: %w", err)
		}
		return nil
	})
	return out, err
}
