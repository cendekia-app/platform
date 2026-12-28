package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (x *cashTx) clearing(ctx context.Context) (value.ID, error) {
	return x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindDepositClearing, Holder: ledger.HolderUnit})
}

func (x *cashTx) correct(ctx context.Context, h domain.Handover, c domain.HandoverCommand) (value.Rupiah, error) {
	var old, original, balance value.Rupiah
	var account, student value.ID
	if _, err := x.Exec(ctx, "SELECT id FROM ledger_account WHERE id=$1 FOR NO KEY UPDATE", h.Cash); err != nil {
		return 0, fmt.Errorf("lock holder: %w", err)
	}
	err := x.QueryRow(ctx, `SELECT l.amount,r.amount,l.account_id,l.student_id,b.balance
 FROM handover_line hl JOIN effective_deposit_line l ON l.id=hl.deposit_line_id
 JOIN deposit_line r ON r.id=l.id
 JOIN savings_account a ON a.id=l.account_id JOIN ledger_account b ON b.id=a.ledger_account_id
 WHERE hl.handover_id=$1 AND l.id=$2 AND l.status='pending'`, h.ID, c.Line).Scan(&old, &original, &account, &student, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, domain.ErrWrongLine
	}
	if err != nil {
		return 0, fmt.Errorf("load correction line: %w", err)
	}
	delta, err := domain.CorrectionDelta(original, old, c.Amount)
	if err != nil {
		return 0, err
	}
	clearing, err := x.clearing(ctx)
	if err != nil {
		return 0, err
	}
	// Reverse only the excess on a downward correction. The original deposit
	// and receipt remain immutable, and savings stay untouched until closure.
	from, to := clearing, h.Cash
	if delta < 0 {
		delta, from, to = -delta, to, from
	}
	id := value.NewID()
	journal, err := x.transfer(ctx, ledger.SourceHandoverCorrection, id, from, to, delta, h.On)
	if err != nil {
		return 0, err
	}
	_, err = x.Exec(ctx, `INSERT INTO handover_correction(id,handover_id,deposit_line_id,old_amount,new_amount,reason,journal_id,created_by,version)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, h.ID, c.Line, old, c.Amount, c.Note, journal, x.actor.Staff, h.Version+1)
	if err != nil {
		return 0, fmt.Errorf("append correction: %w", err)
	}
	return old, x.store.Repo.publish(ctx, x.Tx, domain.DepositCorrected, domain.DepositCorrectedV1{SchemaVersion: 1, UnitID: x.unit, CorrectionID: id, DepositLineID: c.Line, AccountID: account, StudentID: student, OldAmount: old, NewAmount: c.Amount, BalanceAfter: balance, CorrectedBy: x.actor.Staff, BusinessDate: h.On})
}

type studentCredit struct {
	account, ledger value.ID
	amount          value.Rupiah
	lines           []value.ID
	amounts         []value.Rupiah
}

// credit groups a holder's lines by student, including corrections to zero.
// The immutable credit links are the current state of the original slips.
// The lines may add up to more than the cash handed over: the holder may have paid a guardian from that cash. The
// clearing account, which the ledger never lets go below zero, holds exactly what the slips still owe the pupils.
func (x *cashTx) credit(ctx context.Context, h domain.Handover, memo string) error {
	rows, err := x.Query(ctx, `SELECT l.account_id,a.ledger_account_id,sum(l.amount)::bigint,array_agg(l.id ORDER BY l.id),array_agg(l.amount ORDER BY l.id)
 FROM handover_line hl JOIN effective_deposit_line l ON hl.deposit_line_id=l.id
 JOIN savings_account a ON a.id=l.account_id WHERE hl.handover_id=$1 AND l.status='pending'
 GROUP BY l.account_id,a.ledger_account_id ORDER BY l.account_id`, h.ID)
	if err != nil {
		return fmt.Errorf("read handover credits: %w", err)
	}
	credits, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (studentCredit, error) {
		var c studentCredit
		err := row.Scan(&c.account, &c.ledger, &c.amount, &c.lines, &c.amounts)
		if err != nil {
			return c, fmt.Errorf("scan student credit: %w", err)
		}
		return c, nil
	})
	if err != nil {
		return fmt.Errorf("group handover credits: %w", err)
	}
	if len(credits) == 0 {
		return nil
	}
	clearing, err := x.clearing(ctx)
	if err != nil {
		return err
	}
	for chunk := range slices.Chunk(credits, 1000) {
		if err = x.postCredits(ctx, h, clearing, chunk, memo); err != nil {
			return err
		}
	}
	return nil
}

func (x *cashTx) postCredits(ctx context.Context, h domain.Handover, clearing value.ID, credits []studentCredit, memo string) error {
	ref := credits[0].lines[0]
	postings := []ledger.Posting{{Account: clearing}}
	for _, c := range credits {
		if bytes.Compare(c.lines[0][:], ref[:]) < 0 {
			ref = c.lines[0]
		}
		if c.amount > 0 {
			postings[0].Amount += c.amount
			postings = append(postings, ledger.Posting{Account: c.ledger, Amount: -c.amount})
		}
	}
	var journal value.ID
	if len(postings) > 1 {
		var err error
		journal, err = x.book.Post(ctx, x.Tx, ledger.Journal{Source: ledger.SourceDepositCredit, Memo: memo, SourceRef: ref, RecordedBy: x.actor.Staff, On: h.On, Postings: postings})
		if err != nil {
			return err
		}
	}
	for _, c := range credits {
		_, err := x.Exec(ctx, `INSERT INTO handover_credit(deposit_line_id,handover_id,journal_id)
 SELECT unnest($1::uuid[]),$2,$3`, c.lines, h.ID, cashID(journal))
		if err != nil {
			return fmt.Errorf("link credited deposits: %w", err)
		}
		if c.amount == 0 {
			continue
		}
		a, err := x.book.Account(ctx, x.Tx, c.ledger)
		if err != nil {
			return err
		}
		for at := 0; at < len(c.lines); at += 200 {
			end := min(at+200, len(c.lines))
			var chunk value.Rupiah
			for _, amount := range c.amounts[at:end] {
				chunk += amount
			}
			e := domain.DepositCreditedV1{SchemaVersion: 1, UnitID: x.unit, AccountID: c.account, JournalID: journal, HandoverID: h.ID, Amount: chunk, BalanceAfter: a.Balance, LineIDs: c.lines[at:end]}
			if err = x.store.Repo.publish(ctx, x.Tx, domain.DepositCredited, e); err != nil {
				return err
			}
		}
	}
	return nil
}

// Lock in account order before moving cash. Serialize with account closure.
// Under 0001 BR-005 a freeze still permits incoming deposits.
func (x *cashTx) lockCreditAccounts(ctx context.Context, id value.ID) error {
	var allowed bool
	err := x.QueryRow(ctx, `SELECT coalesce(bool_and(status IN ('active','frozen')),true) FROM (
 SELECT a.status FROM savings_account a WHERE a.id IN (
 SELECT l.account_id FROM handover_line hl JOIN effective_deposit_line l ON l.id=hl.deposit_line_id
 WHERE hl.handover_id=$1 AND l.status='pending')
 ORDER BY a.id FOR NO KEY UPDATE
 ) AS accounts`, id).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("lock accounts for handover: %w", err)
	}
	if !allowed {
		return domain.ErrClosed
	}
	return nil
}
