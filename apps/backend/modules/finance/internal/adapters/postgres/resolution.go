package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// resolve moves exactly the latest count to the safe. A zero count or a
// correction down to zero leaves two nonzero legs in the journal.
func (x *cashTx) resolve(ctx context.Context, h domain.Handover, safe value.ID, note string) (value.ID, error) {
	diff := h.Difference()
	spec := ledger.AccountSpec{Kind: ledger.KindSuspense, Holder: ledger.HolderUnit}
	kind, amount := "surplus", -diff
	var holder *value.ID
	if diff > 0 {
		spec = ledger.AccountSpec{Kind: ledger.KindStaffReceivable, Holder: ledger.HolderStaff, HolderID: h.Holder}
		kind, amount, holder = "shortage", diff, &h.Holder
	}
	account, err := x.book.EnsureAccount(ctx, x.Tx, spec)
	if err != nil {
		return value.ID{}, err
	}
	journal, err := x.book.Post(ctx, x.Tx, x.resolutionJournal(h, safe, account))
	if err != nil {
		return journal, err
	}
	_, err = x.Exec(ctx, `INSERT INTO cash_difference(id,kind,source,source_id,custody_account_id,holder_staff_id,amount,business_date,journal_id,note,created_by)
 VALUES($1,$2,'handover',$3,$4,$5,$6,$7,$8,$9,$10)`, *h.DifferenceID, kind, h.ID, h.Cash, holder, amount, x.day, journal, note, x.actor.Staff)
	if err != nil {
		return journal, fmt.Errorf("record handover difference: %w", err)
	}
	if diff > 0 {
		err = x.store.Repo.publish(ctx, x.Tx, domain.ShortageRecorded, domain.ShortageRecordedV1{SchemaVersion: 1, UnitID: x.unit, DifferenceID: *h.DifferenceID, Source: "handover", SourceID: h.ID, HolderStaffID: h.Holder, Amount: amount})
	}
	return journal, err
}

func (x *cashTx) resolutionJournal(h domain.Handover, safe, account value.ID) ledger.Journal {
	diff := h.Difference()
	postings := []ledger.Posting{{Account: account, Amount: diff}}
	if h.Expected > 0 {
		postings = append(postings, ledger.Posting{Account: h.Cash, Amount: -h.Expected})
	}
	if counted := h.Expected - diff; counted > 0 {
		postings = append(postings, ledger.Posting{Account: safe, Amount: counted})
	}
	return ledger.Journal{Source: ledger.SourceHandover, SourceRef: h.ID, RecordedBy: x.actor.Staff, On: x.day, Postings: postings}
}

// Derive the balance and version from immutable settlements.
const differenceSelect = `SELECT d.id,d.kind,d.source,d.source_id,d.custody_account_id,d.holder_staff_id,d.amount,
 d.amount-s.paid AS outstanding, CASE WHEN d.kind='surplus' THEN 'in_suspense' WHEN d.amount=s.paid THEN 'settled' ELSE 'open' END AS status,
 d.business_date,d.created_at,s.version FROM cash_difference d
 CROSS JOIN LATERAL (SELECT coalesce(sum(amount),0)::bigint AS paid,(1+count(*))::integer AS version
 FROM shortage_settlement WHERE unit_id=d.unit_id AND difference_id=d.id) s `

func scanDifference(r pgx.Row) (domain.CashDifference, error) {
	var d domain.CashDifference
	err := r.Scan(&d.ID, &d.Kind, &d.Source, &d.SourceID, &d.Cash, &d.Holder, &d.Amount, &d.Outstanding, &d.Status, &d.On, &d.Created, &d.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, domain.ErrCashMissing
	}
	if err != nil {
		return d, fmt.Errorf("read cash difference: %w", err)
	}
	return d, nil
}

func (s CashStore) Differences(ctx context.Context, a domain.CashActor, q application.DifferenceFilter) ([]domain.CashDifference, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	if err := s.custodyEnabled(ctx); err != nil {
		return nil, err
	}
	if s.Can != nil {
		if err := s.Can(ctx, "finance.cash_difference.read", a.Staff); err != nil {
			return nil, err
		}
	}
	var out []domain.CashDifference
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue("SELECT * FROM ("+differenceSelect+`) r WHERE ($1 OR holder_staff_id=$2) AND ($3='' OR kind=$3)
 AND ($4='' OR status=$4) AND ($5::uuid IS NULL OR holder_staff_id=$5)
 AND ($6::uuid IS NULL OR id<$6) ORDER BY id DESC LIMIT $7`, a.Treasurer || a.Principal || a.Board, a.Staff, q.Kind, q.Status, cashID(q.Holder), cashID(q.After), q.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				d, err := scanDifference(rows)
				if err != nil {
					return err
				}
				out = append(out, d)
			}
			return rows.Err()
		})
	})
	return out, err
}

func (s CashStore) Settle(ctx context.Context, a domain.CashActor, c application.SettlementCommand) (domain.Settlement, bool, error) {
	if !a.Treasurer {
		return domain.Settlement{}, false, domain.ErrForbidden
	}
	if err := s.custodyEnabled(ctx); err != nil {
		return domain.Settlement{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (domain.Settlement, error) {
		var result domain.Settlement
		// Serialize settlement writers without granting UPDATE on immutable
		// differences. Read the balance in a fresh snapshot after the wait.
		_, err := x.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text || $1,1))`, c.ID.String())
		if err != nil {
			return result, fmt.Errorf("lock cash difference: %w", err)
		}
		d, err := scanDifference(x.QueryRow(ctx, differenceSelect+" WHERE d.id=$1", c.ID))
		if err != nil {
			return result, err
		}
		if d.Holder == nil {
			return result, domain.ErrNotShortage
		}
		if a.Staff == *d.Holder {
			return result, domain.ErrSelfCount
		}
		if err = x.permit(ctx, "finance.shortage.settle", *d.Holder); err != nil {
			return result, err
		}
		if err = d.Settle(c.Amount, c.Version); err != nil {
			return result, err
		}
		return x.settle(ctx, d, c)
	})
}

func (x *cashTx) settle(ctx context.Context, d domain.CashDifference, c application.SettlementCommand) (domain.Settlement, error) {
	r := domain.Settlement{ID: value.NewID(), DifferenceID: c.ID, CreatedBy: x.actor.Staff, Amount: c.Amount, Outstanding: d.Outstanding, On: x.day, Created: x.store.Repo.clock.Now()}
	receivable, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindStaffReceivable, Holder: ledger.HolderStaff, HolderID: *d.Holder})
	if err != nil {
		return r, err
	}
	safe, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		return r, err
	}
	journal, err := x.transfer(ctx, ledger.SourceShortageSettlement, r.ID, receivable, safe, c.Amount, x.day)
	if err != nil {
		return r, err
	}
	_, err = x.Exec(ctx, `INSERT INTO shortage_settlement(id,difference_id,amount,note,business_date,journal_id,created_by,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, r.ID, r.DifferenceID, r.Amount, c.Note, r.On, journal, r.CreatedBy, r.Created)
	if err != nil {
		return r, fmt.Errorf("record shortage settlement: %w", err)
	}
	return r, x.record(ctx, "shortage", "settle", d.ID, "open", d.Status, d.Version)
}
