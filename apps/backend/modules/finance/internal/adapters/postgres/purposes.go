package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type Debits struct {
	CashStore
	People  people.Service
	Setting setting.Service
	Roster  roster.Service
}

const purposeSelect = `SELECT p.id,p.name,p.max_amount,p.status,p.pending_action,p.proposed_by,p.proposed_at,p.decided_by,p.decided_at,p.decision_reason,p.version,coalesce(l.balance,0)
 FROM deduction_purpose p LEFT JOIN ledger_account l ON l.id=p.payable_account_id AND l.unit_id=p.unit_id `

func scanPurpose(row pgx.Row, a domain.CashActor) (domain.DeductionPurpose, error) {
	var p domain.DeductionPurpose
	err := row.Scan(&p.ID, &p.Name, &p.MaxAmount, &p.Status, &p.PendingAction, &p.ProposedBy, &p.ProposedAt, &p.DecidedBy, &p.DecidedAt, &p.DecisionReason, &p.Version, &p.PayableBalance)
	if !a.Treasurer && !a.Principal {
		p.PayableBalance = nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrCashMissing
	}
	if err != nil {
		return p, fmt.Errorf("read purposes: %w", err)
	}
	return p, nil
}

func cursorID(token string) (any, error) {
	if token == "" {
		return nil, nil
	}
	id, err := value.ParseID(token)
	if err != nil {
		return nil, domain.ErrCashInvalid
	}
	return id, nil
}

func (s Debits) Purposes(ctx context.Context, a domain.CashActor, status []string, limit int32, cursor string) (domain.DeductionPurposePage, error) {
	page := domain.DeductionPurposePage{Items: []domain.DeductionPurpose{}}
	if err := s.guard(ctx, false); err != nil {
		return page, err
	}
	after, err := cursorID(cursor)
	if err != nil {
		return page, err
	}
	err = s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, purposeSelect+`WHERE (coalesce(cardinality($1::text[]),0)=0 OR p.status=ANY($1)) AND
 ($2::uuid IS NULL OR (p.name,p.id)>(SELECT name,id FROM deduction_purpose WHERE id=$2)) ORDER BY p.name,p.id LIMIT $3`, status, after, limit+1)
		if err != nil {
			return fmt.Errorf("list purposes: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Items) == int(limit) {
				page.NextCursor = new(page.Items[limit-1].ID.String())
				break
			}
			p, err := scanPurpose(rows, a)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, p)
		}
		return rows.Err()
	})
	return page, err
}

func (s Debits) Purpose(ctx context.Context, a domain.CashActor, c domain.PurposeChange) (domain.DeductionPurpose, bool, error) {
	p, replay, err := cashWrite(ctx, s.CashStore, a, c.Key, c, true, func(x *cashTx) (domain.DeductionPurpose, error) {
		var row domain.DeductionPurpose
		kind, action, old := "proposed", "activate", ""
		now := s.Repo.clock.Now()
		if c.Action == "propose" {
			name := strings.TrimSpace(c.Name)
			if utf8.RuneCountInString(name) < 3 {
				return row, domain.Refusal("validation-failed")
			}
			row = domain.DeductionPurpose{ID: value.NewID(), Name: name, MaxAmount: c.Max, Status: "proposed", PendingAction: &action, ProposedBy: a.Staff, ProposedAt: now, Version: 1}
			if _, err := x.Exec(ctx, `INSERT INTO deduction_purpose(id,name,max_amount,status,pending_action,proposed_by,proposed_at) VALUES($1,$2,$3,'proposed','activate',$4,$5)`, row.ID, name, c.Max, a.Staff, now); err != nil {
				return row, fmt.Errorf("propose purpose: %w", err)
			}
		} else {
			var err error
			row, err = scanPurpose(x.QueryRow(ctx, purposeSelect+"WHERE p.id=$1 FOR UPDATE OF p", c.ID), a)
			if err != nil {
				return row, err
			}
			old = row.Status
			if row.PendingAction != nil {
				action = *row.PendingAction
			}
			if err = row.Apply(c, a.Staff, now); err != nil {
				return row, err
			}
			switch c.Action {
			case "approve":
				kind = "approved"
			case "reject":
				kind = "rejected"
			default:
				action = c.Action
			}
			if err = x.updatePurpose(ctx, row); err != nil {
				return row, err
			}
		}
		if _, err := x.Exec(ctx, `INSERT INTO purpose_event(id,purpose_id,kind,action,actor,reason,at) VALUES($1,$2,$3,$4,$5,$6,$7)`, value.NewID(), row.ID, kind, action, a.Staff, row.DecisionReason, now); err != nil {
			return row, fmt.Errorf("record purpose: %w", err)
		}
		if kind == "proposed" {
			if err := s.Repo.publish(ctx, x, domain.PurposeProposed, domain.PurposeProposedV1{SchemaVersion: 1, UnitID: x.unit, PurposeID: row.ID, RequestedBy: a.Staff, PendingAction: action}); err != nil {
				return row, err
			}
		}
		return row, x.record(ctx, "purpose", c.Action, row.ID, old, row.Status)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "purpose_name" {
		err = domain.Refusal("purpose-name-taken")
	}
	return p, replay, err
}

func (x *cashTx) updatePurpose(ctx context.Context, p domain.DeductionPurpose) error {
	var payable *value.ID
	if p.Status == "active" {
		id, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindPayableRecipient, Holder: ledger.HolderRecipient, HolderID: p.ID})
		if err != nil {
			return err
		}
		payable = &id
	}
	_, err := x.Exec(ctx, `UPDATE deduction_purpose SET status=$2,pending_action=$3,proposed_by=$4,proposed_at=$5,decided_by=$6,decided_at=$7,decision_reason=$8,version=$9,payable_account_id=coalesce(payable_account_id,$10) WHERE id=$1`, p.ID, p.Status, p.PendingAction, p.ProposedBy, p.ProposedAt, p.DecidedBy, p.DecidedAt, p.DecisionReason, p.Version, payable)
	if err != nil {
		return fmt.Errorf("change purpose: %w", err)
	}
	return nil
}
