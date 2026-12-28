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

const handoverSelect = `SELECT h.id,h.custody_account_id,h.holder_staff_id,h.created_by,h.business_date,h.status,h.expected_amount,
 h.created_at,h.closed_at,h.version,h.correction_count,
 (SELECT id FROM cash_difference WHERE source='handover' AND source_id=h.id),
 coalesce((SELECT jsonb_agg(jsonb_build_object('Amount',c.counted_amount,'Staff',c.counted_by,'At',c.counted_at) ORDER BY c.version)
 FROM handover_count c WHERE c.handover_id=h.id),'[]'::jsonb)
`

// Only the holder can select a line for correction. The count stays blind
// and writes do not copy deposit details into the idempotency response.
const handoverRead = handoverSelect + `, CASE WHEN h.status='disputed' AND h.holder_staff_id=$2 THEN
 (SELECT jsonb_agg(jsonb_build_object('ID',l.id,'Receipt',r.receipt_number,'Amount',l.amount) ORDER BY r.receipt_number)
 FROM handover_line hl JOIN effective_deposit_line l ON l.id=hl.deposit_line_id
 JOIN deposit_line r ON r.id=l.id
 WHERE hl.handover_id=h.id AND l.status='pending') END,
 CASE WHEN h.status='disputed' THEN ARRAY(
 SELECT DISTINCT l.class_name FROM handover_line hl JOIN deposit_line l ON l.id=hl.deposit_line_id
 WHERE hl.handover_id=h.id AND l.class_name<>'' ORDER BY l.class_name) END FROM handover h WHERE `

func scanHandover(row pgx.Row) (domain.Handover, error) {
	var h domain.Handover
	err := row.Scan(&h.ID, &h.Cash, &h.Holder, &h.Creator, &h.On, &h.State, &h.Expected, &h.Created, &h.Closed, &h.Version, &h.Corrections, &h.DifferenceID, &h.Counts, &h.CorrectionLines, &h.ClassNames)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, domain.ErrCashMissing
	}
	if err != nil {
		return h, fmt.Errorf("read handover: %w", err)
	}
	return h, nil
}

func (s CashStore) Handovers(ctx context.Context, a domain.CashActor, q application.CashFilter) ([]domain.Handover, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	var out []domain.Handover
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(handoverRead+`($1 OR holder_staff_id=$2) AND ($3::uuid IS NULL OR id=$3)
 AND ($4::uuid IS NULL OR custody_account_id=$4) AND ($5::date IS NULL OR business_date >= $5)
 AND ($6::date IS NULL OR business_date <= $6) AND (coalesce(cardinality($7::text[]),0)=0 OR status=ANY($7))
 AND ($8::uuid IS NULL OR id<$8) ORDER BY h.id DESC LIMIT $9`, a.Principal || a.Treasurer || a.Board, a.Staff, cashID(q.ID), cashID(q.Cash), cashDate(q.From), cashDate(q.To), q.States, cashID(q.After), q.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				h, err := scanHandover(rows)
				if err != nil {
					return err
				}
				h.RecountWindowClosed = value.Today(s.Repo.clock).After(h.On)
				out = append(out, h)
			}
			return rows.Err()
		})
	})
	return out, err
}

func cashID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}
func cashDate(d value.Date) any {
	if d.IsZero() {
		return nil
	}
	return d
}

func (s CashStore) ChangeHandover(ctx context.Context, a domain.CashActor, c domain.HandoverCommand) (domain.Handover, bool, error) {
	if err := s.custodyEnabled(ctx); err != nil {
		return domain.Handover{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (domain.Handover, error) {
		if c.Action == "create" {
			return x.submit(ctx, c)
		}
		h, err := scanHandover(x.QueryRow(ctx, handoverSelect+", NULL::jsonb,NULL::text[] FROM handover h WHERE h.id=$1 FOR UPDATE OF h", c.ID))
		if err != nil {
			return h, err
		}
		if err = x.permit(ctx, "finance.handover."+c.Action, h.Holder); err != nil {
			return h, err
		}
		if err = h.Check(a, c, x.day); err != nil {
			return h, err
		}
		h.RecountWindowClosed = x.day.After(h.On)
		from := h.State
		var old value.Rupiah
		if c.Action == "correct" {
			old, err = x.correct(ctx, h, c)
			if err != nil {
				return h, err
			}
		}
		now := s.Repo.clock.Now()
		if err = h.Apply(a, c, old, now); err != nil {
			return h, err
		}
		if c.Action == "count" {
			_, err = x.Exec(ctx, `INSERT INTO handover_count(id,handover_id,counted_amount,expected_amount,counted_by,counted_at,version) VALUES($1,$2,$3,$4,$5,$6,$7)`, value.NewID(), h.ID, c.Amount, h.Expected, a.Staff, now, h.Version)
			if err != nil {
				return h, fmt.Errorf("record count: %w", err)
			}
		}
		if err = x.finish(ctx, h, c); err != nil {
			return h, err
		}
		return h, x.record(ctx, "handover", c.Action, h.ID, from, h.State, h.Version)
	})
}

func (x *cashTx) submit(ctx context.Context, c domain.HandoverCommand) (domain.Handover, error) {
	h := domain.Handover{ID: value.NewID(), Cash: c.Cash, Creator: x.actor.Staff, On: x.day, State: "open", Version: 1, Created: x.store.Repo.clock.Now()}
	var staff bool
	err := x.QueryRow(ctx, `SELECT kind='custody_cash' AND holder_kind='staff',coalesce(holder_id,id),balance FROM ledger_account WHERE id=$1 AND status='open' FOR NO KEY UPDATE`, h.Cash).Scan(&staff, &h.Holder, &h.Expected)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, domain.ErrCashMissing
	}
	if err != nil {
		return h, fmt.Errorf("lock custody: %w", err)
	}
	if !staff {
		return h, domain.ErrNotStaffCash
	}
	if err = x.permit(ctx, "finance.handover.create", h.Holder); err != nil {
		return h, err
	}
	if h.Holder != x.actor.Staff && !x.actor.Treasurer {
		return h, domain.ErrForbidden
	}
	tag, err := x.Exec(ctx, `INSERT INTO handover(id,custody_account_id,holder_staff_id,business_date,expected_amount,created_by,created_at,note)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT DO NOTHING`, h.ID, h.Cash, h.Holder, h.On, h.Expected, h.Creator, h.Created, c.Note)
	if err != nil {
		return h, fmt.Errorf("submit handover: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return h, domain.ErrAlreadyOpen
	}
	lines, err := x.Exec(ctx, `INSERT INTO handover_line(handover_id,deposit_line_id)
 SELECT $1,l.id FROM effective_deposit_line l JOIN deposit d ON (d.unit_id,d.id)=(l.unit_id,l.deposit_id)
 WHERE d.recorded_by=$2 AND l.status='pending' AND NOT EXISTS
 (SELECT FROM handover_line hl JOIN handover h ON (h.unit_id,h.id)=(hl.unit_id,hl.handover_id)
 WHERE hl.deposit_line_id=l.id AND h.status<>'cancelled')`, h.ID, h.Holder)
	if err != nil {
		return h, fmt.Errorf("attach pending lines: %w", err)
	}
	// Without cash there is still something to hand over: slips whose money already went to a guardian.
	if h.Expected <= 0 && lines.RowsAffected() == 0 {
		return h, domain.ErrNothing
	}
	if err = x.record(ctx, "handover", "create", h.ID, "", h.State, h.Version); err != nil {
		return h, err
	}
	return h, x.store.Repo.publish(ctx, x.Tx, domain.HandoverSubmitted, domain.HandoverSubmittedV1{SchemaVersion: 1, UnitID: x.unit, HandoverID: h.ID, CustodyAccountID: h.Cash, HolderStaffID: h.Holder, BusinessDate: h.On})
}

func (x *cashTx) finish(ctx context.Context, h domain.Handover, c domain.HandoverCommand) error {
	var journal value.ID
	var err error
	if h.Closed != nil {
		journal, err = x.closeHandover(ctx, h, c.Note)
		if err != nil {
			return err
		}
	} else if h.State == "disputed" && c.Action == "count" {
		err = x.store.Repo.publish(ctx, x.Tx, domain.HandoverDisputed, domain.HandoverDisputedV1{SchemaVersion: 1, UnitID: x.unit, HandoverID: h.ID, HolderStaffID: h.Holder, CountedBy: x.actor.Staff})
		if err != nil {
			return err
		}
	}
	_, err = x.Exec(ctx, `UPDATE handover SET status=$2,expected_amount=$3,version=$4,closed_at=$5,correction_count=$6,journal_id=$7 WHERE id=$1`, h.ID, h.State, h.Expected, h.Version, h.Closed, h.Corrections, cashID(journal))
	if err != nil {
		return fmt.Errorf("advance handover: %w", err)
	}
	return nil
}

func (x *cashTx) closeHandover(ctx context.Context, h domain.Handover, note string) (value.ID, error) {
	if err := x.lockCreditAccounts(ctx, h.ID); err != nil {
		return value.ID{}, err
	}
	safe, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		return value.ID{}, err
	}
	counted := h.Counts[len(h.Counts)-1].Amount
	var journal value.ID
	var memo string
	if h.DifferenceID != nil {
		h.On = x.day // A separate resolution uses the open day, unlike a late count.
		journal, err = x.resolve(ctx, h, safe, note)
	} else {
		locked, ok, lockErr := x.book.LockedThrough(ctx, x.Tx)
		if lockErr != nil {
			return journal, lockErr
		}
		if ok && !h.On.After(locked) {
			memo = "handover business date " + h.On.String()
			h.On = x.day
		}
		journal, err = x.transferWithMemo(ctx, ledger.SourceHandover, h.ID, h.Cash, safe, counted, h.On, memo)
	}
	if err != nil {
		return journal, err
	}
	if err = x.credit(ctx, h, memo); err != nil {
		return journal, err
	}
	return journal, x.store.Repo.publish(ctx, x.Tx, domain.HandoverClosed, domain.HandoverClosedV1{SchemaVersion: 1, UnitID: x.unit, HandoverID: h.ID, HolderStaffID: h.Holder, Status: h.State, ExpectedAmount: h.Expected, CountedAmount: counted})
}
