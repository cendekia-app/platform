package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// CardStore uses the caller's transaction for both the card and its audit entry.
type CardStore struct {
	Repo  *SavingsRepository
	Audit audit.Service
}

const cardColumns = "id,account_id,code,status,issued_at,blocked_at,version"

func scanCard(row pgx.Row) (domain.IssuedCard, error) {
	var c domain.IssuedCard
	err := row.Scan(&c.ID, &c.Account, &c.Code, &c.Status, &c.IssuedAt, &c.BlockedAt, &c.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, domain.ErrAccountNotFound
	}
	if err != nil {
		return c, fmt.Errorf("read savings card: %w", err)
	}
	return c, nil
}

// Issue serializes replacements with account closure. A duplicate key must
// refer to this account, even when two different accounts race to claim it.
func (s CardStore) Issue(ctx context.Context, account value.ID, key string) (domain.IssuedCard, error) {
	var out domain.IssuedCard
	err := s.Repo.write(ctx, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, "SELECT status FROM savings_account WHERE unit_id=(SELECT tenancy.current_unit()) AND id=$1 FOR UPDATE", account).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrAccountNotFound
		}
		if err != nil {
			return fmt.Errorf("lock savings account: %w", err)
		}
		prior, err := scanCard(tx.QueryRow(ctx, "SELECT "+cardColumns+" FROM savings_card WHERE unit_id=(SELECT tenancy.current_unit()) AND issue_key=$1", key))
		if err == nil {
			if prior.Account != account {
				return domain.ErrIdempotencyKeyReused
			}
			out = prior
			out.Replayed = true
			return nil
		}
		if !errors.Is(err, domain.ErrAccountNotFound) {
			return err
		}
		if status != "active" {
			return domain.ErrInvalidStatus
		}
		old, err := scanCard(tx.QueryRow(ctx, "SELECT "+cardColumns+" FROM savings_card WHERE unit_id=(SELECT tenancy.current_unit()) AND account_id=$1 AND status='active' FOR UPDATE", account))
		if err == nil {
			if _, err = s.block(ctx, tx, old, "replaced"); err != nil {
				return err
			}
		} else if !errors.Is(err, domain.ErrAccountNotFound) {
			return err
		}
		out, err = scanCard(tx.QueryRow(ctx, `INSERT INTO savings_card(id,account_id,code,issue_key,issued_at)
VALUES($1,$2,$3,$4,$5) ON CONFLICT(unit_id,issue_key) DO NOTHING RETURNING `+cardColumns, value.NewID(), account, domain.NewCardCode(), key, s.Repo.clock.Now()))
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.ErrIdempotencyKeyReused
		}
		if err != nil {
			return err
		}
		return s.Audit.Record(ctx, tx, audit.Entry{Action: "finance.savings_card.create", TargetType: "finance.savings_card", TargetID: out.ID, Changes: []audit.Change{{Field: "status", New: []byte(`"active"`)}}})
	})
	return out, err
}

func (s CardStore) Block(ctx context.Context, id value.ID, version int32, reason string) (domain.IssuedCard, error) {
	var out domain.IssuedCard
	err := s.Repo.write(ctx, func(tx pgx.Tx) error {
		c, err := scanCard(tx.QueryRow(ctx, "SELECT "+cardColumns+" FROM savings_card WHERE unit_id=(SELECT tenancy.current_unit()) AND id=$1 FOR UPDATE", id))
		if err != nil {
			return err
		}
		if err = c.CanBlock(version, reason); err != nil {
			return err
		}
		out, err = s.block(ctx, tx, c, reason)
		return err
	})
	return out, err
}

func (s CardStore) block(ctx context.Context, tx pgx.Tx, c domain.IssuedCard, reason string) (domain.IssuedCard, error) {
	out, err := scanCard(tx.QueryRow(ctx, `UPDATE savings_card SET status='blocked',blocked_at=$2,blocked_reason=$3,version=version+1 WHERE id=$1 RETURNING `+cardColumns, c.ID, s.Repo.clock.Now(), reason))
	if err != nil {
		return out, err
	}
	return out, s.Audit.Record(ctx, tx, audit.Entry{Action: "finance.savings_card.block", TargetType: "finance.savings_card", TargetID: c.ID, Note: reason, Changes: []audit.Change{{Field: "status", Old: []byte(`"active"`), New: []byte(`"blocked"`)}}})
}

// ActiveCodes fetches only the printable cards selected by the roster and permission filters.
func (s CardStore) ActiveCodes(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	out := make(map[value.ID]string)
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue("SELECT id,code FROM savings_card WHERE id=ANY($1::uuid[]) AND status='active'", ids).Query(func(rows pgx.Rows) error {
			var id value.ID
			var code string
			_, err := pgx.ForEachRow(rows, []any{&id, &code}, func() error { out[id] = code; return nil })
			if err != nil {
				return fmt.Errorf("read active cards: %w", err)
			}
			return nil
		})
	})
	return out, err
}
