package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// The same serial at two schools must not produce a shared lookup key.
func chipDigest(unit value.ID, chip string) []byte {
	sum := sha256.Sum256([]byte(unit.String() + ":" + chip))
	return sum[:]
}

func (s *StudentStore) CardByChip(ctx context.Context, chip string, on value.Date) (card domain.Card, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		card, err = oneCard(cards(ctx, tx, unit, on, `c.holder_kind='student' AND c.id=(SELECT card_id FROM people.card_chip WHERE unit_id=$1 AND chip_digest=$3)`, chipDigest(unit, chip)))
		return err
	})
	return card, err
}

func (s *StudentStore) LinkChip(ctx context.Context, id value.ID, chip, key string, now time.Time) (again bool, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		_, err := oneCard(cards(ctx, tx, unit, value.DayOf(now), `c.id=$3 AND c.holder_kind='student' AND c.status='active' AND `+holderActive+` FOR UPDATE OF c`, id))
		if err != nil {
			return err
		}
		digest := chipDigest(unit, chip)
		tag, err := tx.Exec(ctx, `INSERT INTO people.card_chip (id,card_id,chip_digest,submission_key,linked_at)
  VALUES ($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, value.NewID(), id, digest, key, now)
		if err != nil {
			return fmt.Errorf("bind card chip: %w", err)
		}
		if tag.RowsAffected() == 1 {
			return s.audit.Record(ctx, tx, application.AuditEntry{Permission: "attendance.device.manage", TargetID: id, Changes: []domain.Change{{Field: "chipLinked", New: "true"}}})
		}
		err = tx.QueryRow(ctx, `SELECT card_id=$2 AND chip_digest=$3 FROM people.card_chip WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key, id, digest).Scan(&again)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return domain.ErrChipTaken
		case err != nil:
			return fmt.Errorf("check chip replay: %w", err)
		case !again:
			return domain.ErrChipReused
		}
		return nil
	})
	return again, err
}
