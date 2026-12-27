package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

var _ application.CardStore = (*StudentStore)(nil)

// holderActive tells whether the holder of card c still belongs to the unit on date $2.
const holderActive = `(CASE c.holder_kind
 WHEN 'student' THEN EXISTS (SELECT FROM people.student s WHERE s.id=c.holder_id AND s.unit_id=c.unit_id AND s.status='active')
 ELSE EXISTS (SELECT FROM people.staff_assignment a WHERE a.staff_id=c.holder_id AND a.unit_id=c.unit_id
  AND a.starts_on<=$2 AND (a.ends_on IS NULL OR a.ends_on>=$2)) END)`

const cardColumns = `c.id,c.holder_kind,c.holder_id,c.code,coalesce(c.blocked_reason,''),c.replaces_id,c.issued_at,c.version,NOT ` + holderActive

func scanCard(row pgx.CollectableRow) (domain.Card, error) {
	var c domain.Card
	err := row.Scan(&c.ID, &c.Kind, &c.Holder, &c.Code, &c.Blocked, &c.Replaces, &c.IssuedAt, &c.Version, &c.HasLeft)
	if err != nil {
		return c, fmt.Errorf("read card: %w", err)
	}
	return c, nil
}

func cards(ctx context.Context, tx pgx.Tx, unit value.ID, on value.Date, rest string, args ...any) ([]domain.Card, error) {
	rows, err := tx.Query(ctx, `SELECT `+cardColumns+` FROM people.card c WHERE c.unit_id=$1 AND `+rest, append([]any{unit, on}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("find cards: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanCard)
	if err != nil {
		return nil, fmt.Errorf("find cards: %w", err)
	}
	return out, nil
}

func oneCard(found []domain.Card, err error) (domain.Card, error) {
	if err != nil {
		return domain.Card{}, err
	}
	if len(found) == 0 {
		return domain.Card{}, domain.ErrNotFound
	}
	return found[0], nil
}

func (s *StudentStore) LatestCards(ctx context.Context, kind string, holders []value.ID, on value.Date) (out []domain.Card, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		out, err = cards(ctx, tx, unit, on, `c.id IN (SELECT DISTINCT ON (l.holder_id) l.id FROM people.card l
 WHERE l.unit_id=$1 AND l.holder_kind=$3 AND l.holder_id=ANY($4::uuid[]) ORDER BY l.holder_id,(l.status='active') DESC,l.issued_at DESC,l.id DESC)
 ORDER BY c.holder_id`, kind, holders)
		return err
	})
	return out, err
}

func (s *StudentStore) CardByCode(ctx context.Context, code string, on value.Date) (card domain.Card, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		card, err = oneCard(cards(ctx, tx, unit, on, `c.code=$3`, code))
		return err
	})
	return card, err
}

func (s *StudentStore) IssueCards(ctx context.Context, kind string, holders []value.ID, now time.Time, on value.Date) (out []domain.Card, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		out, err = cards(ctx, tx, unit, on, `c.holder_kind=$3 AND c.holder_id=ANY($4::uuid[]) AND c.status='active' AND `+holderActive+` ORDER BY c.holder_id`, kind, holders)
		if err != nil {
			return err
		}
		has := make(map[value.ID]bool, len(out))
		for _, c := range out {
			has[c.Holder] = true
		}
		for _, holder := range holders {
			if has[holder] {
				continue
			}
			card, err := s.issue(ctx, tx, unit, on, domain.Card{Kind: kind, Holder: holder, IssuedAt: now}, application.PermCardCreate)
			if errors.Is(err, domain.ErrNotFound) {
				continue // left, or never here: the answer leaves them out
			}
			if err != nil {
				return err
			}
			out = append(out, card)
		}
		return nil
	})
	return out, err
}

// issue inserts a card for an active holder. When somebody else issued one at the same moment, that card is returned.
func (s *StudentStore) issue(ctx context.Context, tx pgx.Tx, unit value.ID, on value.Date, c domain.Card, permission string) (domain.Card, error) {
	id := value.NewID()
	tag, err := tx.Exec(ctx, `INSERT INTO people.card (id,unit_id,holder_kind,holder_id,code,replaces_id,issued_at)
 SELECT c.id,c.unit_id,c.holder_kind,c.holder_id,$5,$6,$7 FROM (SELECT $3::uuid AS id,$1::uuid AS unit_id,$4::text AS holder_kind,$8::uuid AS holder_id) c
 WHERE `+holderActive+` ON CONFLICT (unit_id,holder_kind,holder_id) WHERE status='active' DO NOTHING`,
		unit, on, id, c.Kind, domain.NewCardCode(), c.Replaces, c.IssuedAt, c.Holder)
	if err != nil {
		return c, fmt.Errorf("issue card: %w", err)
	}
	card, err := oneCard(cards(ctx, tx, unit, on, `c.holder_kind=$3 AND c.holder_id=$4 AND c.status='active' AND `+holderActive, c.Kind, c.Holder))
	if err != nil || tag.RowsAffected() == 0 {
		return card, err
	}
	card.Issued = true
	return card, s.audit.Record(ctx, tx, application.AuditEntry{Permission: permission, TargetID: card.ID, Changes: []domain.Change{{Field: "status", New: "active"}}})
}

func (s *StudentStore) StopCard(ctx context.Context, id value.ID, version int32, reason string, replace bool, now time.Time, on value.Date) (card domain.Card, err error) {
	err = s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		card, err = oneCard(cards(ctx, tx, unit, on, `c.id=$3 FOR UPDATE OF c`, id))
		if err != nil {
			return err
		}
		if err := card.CanBlock(version); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE people.card SET status='blocked',blocked_reason=$3,blocked_at=$4,version=version+1 WHERE unit_id=$1 AND id=$2`, unit, id, reason, now); err != nil {
			return fmt.Errorf("block card: %w", err)
		}
		if err := s.audit.Record(ctx, tx, application.AuditEntry{Permission: application.PermCardBlock, TargetID: id, Changes: []domain.Change{{Field: "status", Old: "active", New: "blocked"}, {Field: "reason", New: reason}}}); err != nil {
			return err
		}
		if !replace {
			card, err = oneCard(cards(ctx, tx, unit, on, `c.id=$3`, id))
			return err
		}
		card, err = s.issue(ctx, tx, unit, on, domain.Card{Kind: card.Kind, Holder: card.Holder, Replaces: &id, IssuedAt: now}, application.PermCardReplace)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrHolderLeft
		}
		return err
	})
	return card, err
}
