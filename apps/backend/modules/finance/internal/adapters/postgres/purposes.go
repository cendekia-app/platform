package postgres

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

const purposeColumns = `SELECT p.id,p.name,p.max_amount,p.status,p.pending_action,b.balance,p.proposed_by,p.proposed_at,p.decided_by,p.decided_at,p.decision_reason,p.version,coalesce(u.uses,0)
FROM deduction_purpose p LEFT JOIN ledger_account b ON b.id=p.payable_account_id
LEFT JOIN (SELECT purpose_id,count(*) AS uses FROM debit_request WHERE kind='deduction' AND status='approved' GROUP BY purpose_id) u ON u.purpose_id=p.id`

func readPurpose(row pgx.Row) (application.DeductionPurpose, error) {
	var p application.DeductionPurpose
	err := row.Scan(&p.ID, &p.Name, &p.MaxAmount, &p.Status, &p.PendingAction, &p.PayableBalance, &p.ProposedBy, &p.ProposedAt, &p.DecidedBy, &p.DecidedAt, &p.DecisionReason, &p.Version, &p.UseCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrCashMissing
	}
	return p, requestFailure("purposes", err)
}

func (s CashStore) Purposes(ctx context.Context, q application.RequestQuery) ([]application.DeductionPurpose, error) {
	if err := s.enabled(ctx, "finance.deduction"); err != nil {
		return nil, err
	}
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	var items []application.DeductionPurpose
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, purposeColumns+`
 WHERE (coalesce(cardinality($1::text[]),0)=0 OR p.status=ANY($1))
 AND ($2='' OR (p.name_key,p.id)>(SELECT name_key,id FROM deduction_purpose WHERE id=nullif($2,'')::uuid))
 ORDER BY p.name_key,p.id LIMIT $3`, q.Status, q.Cursor, q.Limit+1)
		if err != nil {
			return requestFailure("purposes", err)
		}
		items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (application.DeductionPurpose, error) { return readPurpose(r) })
		return requestFailure("purposes", err)
	})
	return items, err
}

func (s CashStore) ChangePurpose(ctx context.Context, a domain.CashActor, c application.PurposeCommand) (application.DeductionPurpose, error) {
	if err := s.enabled(ctx, "finance.deduction"); err != nil {
		return application.DeductionPurpose{}, err
	}
	p, _, err := cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.DeductionPurpose, error) {
		var p application.DeductionPurpose
		kind, action, old := "proposed", "activate", ""
		if c.Action == "create" {
			c.Name = strings.TrimSpace(c.Name)
			if utf8.RuneCountInString(c.Name) < 3 {
				return p, domain.ErrInvalidStatus
			}
			c.ID = value.NewID()
			tag, err := x.Exec(ctx, `INSERT INTO deduction_purpose(id,name,max_amount,status,pending_action,proposed_by,proposed_at)
VALUES ($1,$2,$3,'proposed','activate',$4,$5) ON CONFLICT DO NOTHING`, c.ID, c.Name, c.MaxAmount, a.Staff, s.Repo.clock.Now())
			if err != nil {
				return p, requestFailure("purposes", err)
			}
			if tag.RowsAffected() == 0 {
				return p, application.ErrPurposeTaken
			}
		} else {
			current, err := readPurpose(x.QueryRow(ctx, purposeColumns+" WHERE p.id=$1 FOR UPDATE OF p", c.ID))
			if err != nil {
				return p, err
			}
			if current.Version != c.Version {
				return p, domain.ErrStaleVersion
			}
			old = current.Status
			kind, action, err = x.transitionPurpose(ctx, current, c)
			if err != nil {
				return p, err
			}
		}
		_, err := x.Exec(ctx, `INSERT INTO purpose_event(id,purpose_id,kind,action,actor,reason) VALUES($1,$2,$3,$4,$5,NULLIF($6,''))`, value.NewID(), c.ID, kind, action, a.Staff, c.Reason)
		if err != nil {
			return p, requestFailure("purposes", err)
		}
		p, err = readPurpose(x.QueryRow(ctx, purposeColumns+" WHERE p.id=$1", c.ID))
		if err != nil {
			return p, err
		}
		if kind == "proposed" {
			err = s.Repo.publish(ctx, x.Tx, domain.PurposeProposed, domain.PurposeProposedV1{SchemaVersion: 1, UnitID: x.unit, PurposeID: c.ID, RequestedBy: a.Staff, PendingAction: action})
			if err != nil {
				return p, err
			}
		}
		return p, x.record(ctx, "purpose", c.Action, c.ID, old, p.Status, p.Version)
	})
	return p, err
}

func (x *cashTx) transitionPurpose(ctx context.Context, p application.DeductionPurpose, c application.PurposeCommand) (string, string, error) {
	now := x.store.Repo.clock.Now()
	if err := validatePurposeAction(p, c, x.actor.Staff); err != nil {
		return "", "", err
	}
	if p.PendingAction == nil {
		_, err := x.Exec(ctx, `UPDATE deduction_purpose SET pending_action=$2,proposed_by=$3,proposed_at=$4,decided_by=NULL,decided_at=NULL,decision_reason=NULL,version=version+1 WHERE id=$1`, p.ID, c.Action, x.actor.Staff, now)
		return "proposed", c.Action, requestFailure("purposes", err)
	}
	action := *p.PendingAction
	kind := "rejected"
	var payable *value.ID
	switch c.Action {
	case "approve":
		kind = "approved"
		p.Status = "active"
		if action == "deactivate" {
			p.Status = "deactivated"
		}
		if action == "activate" {
			id, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindPayableRecipient, Holder: ledger.HolderRecipient, HolderID: p.ID})
			if err != nil {
				return "", "", err
			}
			payable = &id
		}
	case "reject":
		if action == "activate" {
			p.Status = "rejected"
		}
	default:
		return "", "", application.ErrRequestClosed
	}
	_, err := x.Exec(ctx, `UPDATE deduction_purpose SET status=$2,pending_action=NULL,payable_account_id=coalesce(payable_account_id,$3),decided_by=$4,decided_at=$5,decision_reason=nullif($6,''),version=version+1 WHERE id=$1`, p.ID, p.Status, payable, x.actor.Staff, now, c.Reason)
	return kind, action, requestFailure("purposes", err)
}

func validatePurposeAction(p application.DeductionPurpose, c application.PurposeCommand, staff value.ID) error {
	decision := c.Action == "approve" || c.Action == "reject"
	if p.PendingAction == nil {
		if decision {
			return application.ErrNoChange
		}
		if (p.Status != "active" || c.Action != "deactivate") && (p.Status != "deactivated" || c.Action != "reactivate") {
			return application.ErrPurposeState
		}
		return nil
	}
	if !decision {
		return application.ErrPurposePending
	}
	if p.ProposedBy == staff {
		return application.ErrMaker
	}
	return nil
}
