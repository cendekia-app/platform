package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (r *SavingsRepository) ActivateCustody(ctx context.Context, e event.Event) error {
	var change entitlement.ModuleActivatedV1
	if err := json.Unmarshal(e.Payload, &change); err != nil {
		return fmt.Errorf("decode activation: %w", err)
	}
	if change.Module != "finance" {
		return nil
	}
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit != e.UnitID || change.UnitID != scope.Unit {
		return tenancy.ErrForbidden
	}
	return event.Once(ctx, r.pool, "finance.activate_custody", e, func(ctx context.Context, tx pgx.Tx) error {
		book := r.book()
		for _, spec := range []ledger.AccountSpec{{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe}, {Kind: ledger.KindSuspense, Holder: ledger.HolderUnit}} {
			if _, err := book.EnsureAccount(ctx, tx, spec); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO ledger_period DEFAULT VALUES ON CONFLICT (unit_id) DO NOTHING`); err != nil {
			return fmt.Errorf("initialize posting calendar: %w", err)
		}
		return nil
	})
}

func (s CashStore) allowCustody(ctx context.Context, a domain.CashActor, permission string, write bool) error {
	if err := s.guard(ctx, write); err != nil {
		return err
	}
	if err := s.custodyEnabled(ctx); err != nil {
		return err
	}
	if s.Can != nil {
		return s.Can(ctx, permission, a.Staff)
	}
	return nil
}

// recountPending holds for a disputed handover h that staff has not recounted
// while the recount window, which closes after today, is open (FR-007).
func recountPending(staff, today string) string {
	return `h.status='disputed' AND h.business_date>=` + today + ` AND h.created_by<>` + staff + `
 AND NOT EXISTS (SELECT FROM handover_count c
  WHERE c.unit_id=h.unit_id AND c.handover_id=h.id AND c.counted_by=` + staff + `
  AND c.version>(SELECT min(c0.version) FROM handover_count c0 WHERE c0.unit_id=h.unit_id AND c0.handover_id=h.id))`
}

// Use the same IDs as handovers and journal postings. Never select a hidden
// staff balance into the response, including when a principal still has an
// open handover or an open-window disputed handover they have not recounted.
var custodyRows = `SELECT l.id,CASE WHEN l.kind='bank' THEN 'bank' ELSE l.holder_kind END AS kind,
 CASE WHEN l.holder_kind='staff' THEN l.holder_id END AS holder,
 coalesce(b.label,CASE WHEN l.holder_kind='safe' THEN 'Brankas' ELSE 'Kas petugas' END) AS label,
 b.bank_name,b.account_number_last4,
 CASE WHEN (l.holder_kind='staff' AND l.holder_id=$2)
  OR (($1 OR $3) AND l.holder_kind<>'staff')
  OR ($1 AND l.holder_kind='staff' AND NOT EXISTS (
   SELECT 1 FROM handover h
   WHERE h.unit_id=l.unit_id AND h.custody_account_id=l.id
    AND (h.status='open' OR (` + recountPending("$2", "$5") + `))
  ))
 THEN l.balance END AS balance,
 CASE WHEN l.status='open' THEN 'active' ELSE 'closed' END AS status,l.opened_at
 FROM ledger_account l LEFT JOIN bank_account b ON (b.unit_id,b.ledger_account_id)=(l.unit_id,l.id)
 WHERE (l.kind='custody_cash' OR (l.kind='bank' AND b.id IS NOT NULL))
 AND ($1 OR $3 OR $4 OR (l.holder_kind='staff' AND l.holder_id=$2))`

func scanCustody(row pgx.Row) (domain.CustodyAccount, error) {
	var a domain.CustodyAccount
	err := row.Scan(&a.ID, &a.Kind, &a.Holder, &a.Label, &a.Bank, &a.Last4, &a.Balance, &a.Status, &a.Created)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, domain.ErrCashMissing
	}
	if err != nil {
		return a, fmt.Errorf("read custody account: %w", err)
	}
	return a, nil
}

func (s CashStore) Accounts(ctx context.Context, a domain.CashActor, q application.CustodyFilter) ([]domain.CustodyAccount, error) {
	if err := s.allowCustody(ctx, a, "finance.custody.read", false); err != nil {
		return nil, err
	}
	today := value.Today(s.Repo.clock)
	var out []domain.CustodyAccount
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue("WITH visible AS ("+custodyRows+`) SELECT * FROM visible WHERE ($6::uuid IS NULL OR id=$6)
 AND ($7='' OR kind=$7) AND ($8='' OR status=$8)
 AND ($9::uuid IS NULL OR (kind,label,id)>(SELECT kind,label,id FROM visible WHERE id=$9))
 ORDER BY kind,label,id LIMIT $10`, a.Principal, a.Staff, a.Treasurer, a.Board, today, cashID(q.ID), q.Kind, q.Status, cashID(q.After), q.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				r, err := scanCustody(rows)
				if err != nil {
					return err
				}
				out = append(out, r)
			}
			return rows.Err()
		})
	})
	return out, err
}

func (s CashStore) CreateBank(ctx context.Context, a domain.CashActor, c domain.BankCommand) (domain.CustodyAccount, bool, error) {
	if !a.Principal {
		return domain.CustodyAccount{}, false, domain.ErrForbidden
	}
	if !c.Valid() {
		return domain.CustodyAccount{}, false, domain.ErrCashInvalid
	}
	if err := s.allowCustody(ctx, a, "finance.bank_account.create", true); err != nil {
		return domain.CustodyAccount{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (domain.CustodyAccount, error) {
		id := value.NewID()
		account, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindBank, Holder: ledger.HolderBankAccount, HolderID: id})
		if err != nil {
			return domain.CustodyAccount{}, err
		}
		_, err = x.Exec(ctx, `INSERT INTO bank_account(id,ledger_account_id,label,bank_name,account_number_last4,created_by) VALUES($1,$2,$3,$4,$5,$6)`, id, account, c.Label, c.Bank, c.Last4, a.Staff)
		if err != nil {
			return domain.CustodyAccount{}, fmt.Errorf("create bank account: %w", err)
		}
		r, err := x.custody(ctx, account)
		if err != nil {
			return r, err
		}
		return r, x.record(ctx, "bank_account", "create", account, "", "active", 1)
	})
}

func (x *cashTx) custody(ctx context.Context, id value.ID) (domain.CustodyAccount, error) {
	a := x.actor
	return scanCustody(x.QueryRow(ctx, custodyRows+" AND l.id=$6", a.Principal, a.Staff, a.Treasurer, a.Board, value.Today(x.store.Repo.clock), id))
}

func (s CashStore) Transfer(ctx context.Context, a domain.CashActor, c domain.TransferCommand) (domain.CashTransfer, bool, error) {
	if !a.Treasurer {
		return domain.CashTransfer{}, false, domain.ErrForbidden
	}
	if err := s.allowCustody(ctx, a, "finance.cash_transfer.create", true); err != nil {
		return domain.CashTransfer{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (domain.CashTransfer, error) {
		r := domain.CashTransfer{ID: value.NewID(), From: c.From, To: c.To, Amount: c.Amount, Reference: c.Reference, On: x.day, Actor: a.Staff, Created: s.Repo.clock.Now()}
		from, err := x.custody(ctx, c.From)
		if err != nil {
			return r, err
		}
		to, err := x.custody(ctx, c.To)
		if err != nil {
			return r, err
		}
		if r.Kind, err = c.Check(from, to); err != nil {
			return r, err
		}
		journal, err := x.transfer(ctx, ledger.SourceCashTransfer, r.ID, c.From, c.To, c.Amount, x.day)
		if err != nil {
			return r, err
		}
		_, err = x.Exec(ctx, `INSERT INTO cash_transfer(id,kind,from_account_id,to_account_id,amount,reference,business_date,journal_id,created_by,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, r.ID, r.Kind, r.From, r.To, r.Amount, r.Reference, r.On, journal, r.Actor, r.Created)
		if err != nil {
			return r, fmt.Errorf("record cash transfer: %w", err)
		}
		return r, x.record(ctx, "cash_transfer", "create", r.ID, "", "posted", 1)
	})
}

func (s CashStore) Transfers(ctx context.Context, a domain.CashActor, q application.CashFilter) ([]domain.CashTransfer, error) {
	if !a.Treasurer && !a.Principal && !a.Board {
		return nil, domain.ErrForbidden
	}
	if err := s.allowCustody(ctx, a, "finance.cash_transfer.read", false); err != nil {
		return nil, err
	}
	var out []domain.CashTransfer
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,kind,from_account_id,to_account_id,amount,reference,business_date,created_by,created_at FROM cash_transfer
 WHERE ($1::date IS NULL OR business_date>=$1) AND ($2::date IS NULL OR business_date<=$2)
 AND ($3::uuid IS NULL OR (created_at,id)<(SELECT created_at,id FROM cash_transfer WHERE id=$3))
 ORDER BY created_at DESC,id DESC LIMIT $4`, cashDate(q.From), cashDate(q.To), cashID(q.After), q.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var r domain.CashTransfer
				if err := rows.Scan(&r.ID, &r.Kind, &r.From, &r.To, &r.Amount, &r.Reference, &r.On, &r.Actor, &r.Created); err != nil {
					return fmt.Errorf("read transfer: %w", err)
				}
				out = append(out, r)
			}
			return rows.Err()
		})
	})
	return out, err
}
