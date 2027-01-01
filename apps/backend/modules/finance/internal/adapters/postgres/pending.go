package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Directory checks entitlement, clearance, channel policy, staff permission
// and dated roster relations. Placed finds the enrolled students; Members
// returns their accounts and locks the snapshots for a write, including
// their pending totals.
type Directory interface {
	Authorize(context.Context, pgx.Tx, value.Date, domain.Selection, bool) (application.Access, error)
	Placed(context.Context, pgx.Tx, value.Date, domain.Selection) (domain.Placed, error)
	Members(context.Context, pgx.Tx, domain.Placed, domain.Selection, bool) ([]domain.Candidate, string, error)
}

// Numbering is the transaction-bound subset of setting.Service.
type Numbering interface {
	Policy(context.Context, string, value.Date, any) error
	NextNumbers(context.Context, pgx.Tx, string, value.Date, int) ([]string, error)
}

// CardLocker reads the named card under a share lock until posting commits.
type CardLocker interface {
	LockCard(context.Context, pgx.Tx, value.ID) (domain.Card, error)
}

// Rollout defaults the teller feature to off.
type Rollout interface {
	Enabled(context.Context, string, value.ID, bool) (bool, error)
}

// PendingStore requires both ports before enabling money movement.
type PendingStore struct {
	ReceiptNames func(context.Context, value.ID, value.ID, value.Date) (staff, class string, err error)
	Repo         *SavingsRepository
	Access       access.Service
	Directory    Directory
	Numbers      Numbering
	Cards        CardLocker
	Flags        Rollout
}

func (s PendingStore) counter(ctx context.Context, a application.Access) (value.ID, error) {
	if s.Access != nil {
		return application.CounterStaff(ctx, s.Access, s.Access)
	}
	if a.Role == "treasurer" {
		return a.Staff, nil
	}
	return value.ID{}, nil
}

type session struct {
	tx     pgx.Tx
	book   *ledger.Book
	on     value.Date
	access application.Access
	class  value.ID
}

func (s PendingStore) tellerEnabled(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return domain.ErrUnavailable
	}
	enabled, err := s.Flags.Enabled(ctx, "finance.teller_deposit", scope.Unit, false)
	if err != nil {
		return err
	}
	if !enabled {
		return domain.ErrChannelDisabled
	}
	return nil
}

func (s PendingStore) providers(ctx context.Context, write bool) error {
	if s.Directory == nil || (write && s.Numbers == nil) {
		if write && s.Repo != nil && s.Repo.Region != nil {
			scope, _ := tenancy.From(ctx)
			if _, err := s.Repo.RegionalClearance(ctx, scope.Unit, value.Today(s.Repo.clock)); err != nil {
				return err
			}
		}
		return domain.ErrUnavailable
	}
	return nil
}

func (s PendingStore) scoped(ctx context.Context, q domain.Selection, write bool, run func(session) error) error {
	if err := s.providers(ctx, write); err != nil {
		return err
	}
	teller := q.Account != (value.ID{})
	if teller {
		if err := s.tellerEnabled(ctx); err != nil {
			return err
		}
	}
	err := pgx.BeginFunc(ctx, s.Repo.pool, func(tx pgx.Tx) error {
		if err := db.InTenantBatch(ctx, tx, func(b *pgx.Batch) { b.Queue("SET LOCAL lock_timeout = '5s'") }); err != nil {
			return err
		}
		book := s.Repo.book()
		day, err := book.OpenDayShared(ctx, tx)
		if err != nil {
			return err
		}
		access, err := s.Directory.Authorize(ctx, tx, day, q, write)
		if err != nil {
			return err
		}
		var class value.ID
		if teller {
			class, err = access.TellerClass()
		} else {
			class, err = access.Class(q.Class)
		}
		if err != nil {
			return err
		}
		return run(session{tx, book, day, access, class})
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
		return ledger.ErrBusy
	}
	if err != nil {
		return fmt.Errorf("deposit transaction: %w", err)
	}
	return nil
}

// Submit serializes retries on the unit key and saves the receipt snapshots
// together with the journals. No partially completed batch is visible.
func (s PendingStore) Submit(ctx context.Context, d domain.Submission) (domain.RecordedDeposit, error) {
	var out domain.RecordedDeposit
	q := domain.Selection{Class: d.Class}
	channel := "collective"
	if d.Teller {
		if len(d.Lines) != 1 || d.Lines[0].AccountID == (value.ID{}) {
			return out, domain.ErrNotRegistered
		}
		q.Account = d.Lines[0].AccountID
		channel = "teller"
	}
	err := s.scoped(ctx, q, true, func(x session) error {
		out = domain.RecordedDeposit{ID: value.NewID(), Class: x.class, Staff: x.access.Staff, On: x.on, Channel: channel, Note: d.Note}
		found, err := x.claim(ctx, d, &out)
		if err != nil || found {
			return err
		}
		if err := s.checkPolicies(ctx, channel, x.on, d.Lines); err != nil {
			return err
		}
		if err := s.Repo.RequireClearance(ctx, x.tx, x.on); err != nil {
			return err
		}
		if d.Teller && d.Card != nil {
			if s.Cards == nil {
				return domain.ErrUnavailable
			}
			card, err := s.Cards.LockCard(ctx, x.tx, *d.Card)
			if err != nil {
				return err
			}
			if err := card.Check(*d.Card, q.Account); err != nil {
				return err
			}
		}
		return s.post(ctx, x, d, &out)
	})
	if err != nil {
		return domain.RecordedDeposit{}, fmt.Errorf("submit deposit: %w", err)
	}
	return out, nil
}

// checkPolicies applies the unit's rules for the posting day: the channel, then each line's limit.
func (s PendingStore) checkPolicies(ctx context.Context, channel string, on value.Date, lines []domain.DepositLine) error {
	var channels []string
	if err := s.Numbers.Policy(ctx, "finance.collection_channels", on, &channels); err != nil {
		return fmt.Errorf("read collection channels: %w: %w", domain.ErrUnavailable, err)
	}
	if !slices.Contains(channels, channel) {
		return domain.ErrChannelDisabled
	}
	return s.checkLineLimit(ctx, on, lines)
}

// checkLineLimit refuses the whole submission if a line is above the unit's limit on the posting day (spec 0001).
func (s PendingStore) checkLineLimit(ctx context.Context, on value.Date, lines []domain.DepositLine) error {
	var limit setting.AmountLimit
	if err := s.Numbers.Policy(ctx, "finance.deposit_line_max_amount", on, &limit); err != nil {
		return fmt.Errorf("read deposit limit: %w: %w", domain.ErrUnavailable, err)
	}
	for i, l := range lines {
		if !limit.NoLimit && l.Amount > limit.Amount {
			return domain.LineOverLimit{Index: i}
		}
	}
	return nil
}

func (x session) claim(ctx context.Context, d domain.Submission, out *domain.RecordedDeposit) (bool, error) {
	body, err := json.Marshal([]any{out.Staff, out.Channel, d})
	if err != nil {
		return false, fmt.Errorf("encode submission: %w", err)
	}
	hash := sha256.Sum256(body)
	tag, err := x.tx.Exec(ctx, "INSERT INTO idempotency(key,batch_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", d.Key, out.ID)
	if err != nil {
		return false, fmt.Errorf("reserve deposit: %w", err)
	}
	if tag.RowsAffected() == 1 {
		_, err = x.tx.Exec(ctx, `INSERT INTO deposit(id,request_hash,channel,class_group_id,recorded_by,posted_on,note)
 VALUES ($1,$2,$3,$4,$5,$6,$7)`, out.ID, hash[:], out.Channel, optionalID(out.Class), out.Staff, out.On, out.Note)
		if err != nil {
			return false, fmt.Errorf("save deposit: %w", err)
		}
		return false, nil
	}
	var saved []byte
	err = x.tx.QueryRow(ctx, `SELECT d.id,d.request_hash,d.posted_on,coalesce(d.class_group_id,'00000000-0000-0000-0000-000000000000'::uuid) FROM idempotency i
 JOIN deposit d ON (d.unit_id,d.id)=(i.unit_id,i.batch_id) WHERE i.key=$1`, d.Key).Scan(&out.ID, &saved, &out.On, &out.Class)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, domain.ErrIdempotencyKeyReused
	}
	if err != nil {
		return false, fmt.Errorf("find deposit: %w", err)
	}
	if !bytes.Equal(saved, hash[:]) {
		return false, domain.ErrIdempotencyKeyReused
	}
	if !d.Teller && out.Class != x.class {
		return false, domain.ErrForbidden
	}
	rows, err := x.tx.Query(ctx, `SELECT id,account_id,amount,journal_id,receipt_id,receipt_number
 FROM deposit_line WHERE deposit_id=$1 ORDER BY position`, out.ID)
	if err != nil {
		return false, fmt.Errorf("read slips: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var l domain.RecordedLine
		if err := rows.Scan(&l.ID, &l.AccountID, &l.Amount, &l.Journal, &l.Receipt, &l.Number); err != nil {
			return false, fmt.Errorf("scan slip: %w", err)
		}
		out.Lines = append(out.Lines, l)
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate slips: %w", err)
	}
	out.Replayed = true
	return true, nil
}

func (x session) lock(ctx context.Context) (value.ID, value.ID, error) {
	cash, err := x.book.EnsureAccount(ctx, x.tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderStaff, HolderID: x.access.Staff})
	if err != nil {
		return cash, value.ID{}, err
	}
	clearing, err := x.book.EnsureAccount(ctx, x.tx, ledger.AccountSpec{Kind: ledger.KindDepositClearing, Holder: ledger.HolderUnit})
	if err != nil {
		return cash, clearing, err
	}
	// Spec 0001 orders custody before clearing, regardless of UUID order.
	for _, id := range []value.ID{cash, clearing} {
		if _, err := x.tx.Exec(ctx, "SELECT id FROM ledger_account WHERE id=$1 FOR NO KEY UPDATE", id); err != nil {
			return cash, clearing, fmt.Errorf("lock ledger account: %w", err)
		}
	}
	return cash, clearing, nil
}

func (s PendingStore) post(ctx context.Context, x session, d domain.Submission, out *domain.RecordedDeposit) error {
	// Ask the other modules before taking the clearing lock, which every deposit of the school waits for.
	staffName, className, err := s.snapshotNames(ctx, out)
	if err != nil {
		return err
	}
	q := domain.Selection{Class: x.class}
	if d.Teller {
		q.Account = d.Lines[0].AccountID
	}
	placed, err := s.Directory.Placed(ctx, x.tx, x.on, q)
	if err != nil {
		return err
	}
	cash, clearing, err := x.lock(ctx)
	if err != nil {
		return err
	}
	members, _, err := s.Directory.Members(ctx, x.tx, placed, q, true)
	if err != nil {
		return err
	}
	accounts := make(map[value.ID]domain.Candidate, len(members))
	for _, m := range members {
		accounts[m.Account] = m
	}
	if err := application.ValidateLines(d, x.class, accounts); err != nil {
		// Keep the failing line internally, but hide accounts outside the authorised roster.
		var mismatch domain.ClassMismatch
		if errors.As(err, &mismatch) {
			if _, visible := accounts[d.Lines[mismatch.Index].AccountID]; !visible {
				return errors.Join(access.ErrNotFound, err)
			}
		}
		return err
	}
	suggestions, err := x.history(ctx, members, d.Teller, value.ID{}, value.Today(s.Repo.clock))
	if err != nil {
		return err
	}
	scope, _ := tenancy.From(ctx)
	var classGroupID *value.ID
	if out.Class != (value.ID{}) {
		classGroupID = &out.Class
	}
	event := domain.DepositCreatedV1{SchemaVersion: 1, UnitID: &scope.Unit, BatchID: out.ID, Channel: &out.Channel, PostedOn: &out.On, RecordedBy: &out.Staff, ClassGroupID: classGroupID, Total: d.Total(), Count: len(d.Lines)}
	if err := s.postLines(ctx, x, d, cash, clearing, out); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	for i, l := range out.Lines {
		a := accounts[l.AccountID]
		if a.Name == "" {
			return domain.ErrUnavailable
		}
		suggestion := suggestions[l.AccountID]
		batch.Queue(`INSERT INTO deposit_line(id,deposit_id,position,account_id,student_id,journal_id,amount,
 receipt_id,receipt_number,balance_after,pending_amount,actor_role,basis,suggestion,student_name,staff_name,class_name)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NULLIF($14::bigint,0),$15,$16,nullif($17,''))`,
			l.ID, out.ID, i+1, l.AccountID, a.Student, l.Journal, l.Amount, l.Receipt, l.Number, a.Balance, a.Pending+l.Amount, x.access.Role, suggestion.Basis, suggestion.Amount, a.Name, staffName, className)
		event.Lines = append(event.Lines, domain.DepositEventLine{LineID: l.ID, AccountID: l.AccountID, StudentID: a.Student, Amount: l.Amount, ReceiptID: l.Receipt})
	}
	batch.Queue("INSERT INTO outbox(id,name,occurred_at,payload) VALUES ($1,$2,$3,$4)", value.NewID(), domain.DepositCreated, s.Repo.clock.Now(), event)
	if err := x.tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("issue receipts: %w", err)
	}
	return nil
}

func (s PendingStore) postLines(ctx context.Context, x session, d domain.Submission, cash, clearing value.ID, out *domain.RecordedDeposit) error {
	// claim has already returned any replay. Each new line has its own source and journal.
	out.Lines = make([]domain.RecordedLine, len(d.Lines))
	journals := make([]ledger.Journal, len(d.Lines))
	for i, line := range d.Lines {
		out.Lines[i] = domain.RecordedLine{DepositLine: line, ID: value.NewID(), Receipt: value.NewID()}
		journals[i] = application.PendingJournal(*out, out.Lines[i], cash, clearing)
	}
	posted, err := x.book.PostAll(ctx, x.tx, journals)
	if err != nil {
		return err
	}
	numbers, err := s.Numbers.NextNumbers(ctx, x.tx, "finance.receipt", x.on, len(out.Lines))
	if err != nil {
		return err
	}
	if len(numbers) != len(out.Lines) {
		return domain.ErrUnavailable
	}
	for i := range out.Lines {
		out.Lines[i].Journal, out.Lines[i].Number = posted[i], numbers[i]
	}
	return nil
}

func (s PendingStore) snapshotNames(ctx context.Context, out *domain.RecordedDeposit) (string, string, error) {
	if s.ReceiptNames == nil {
		return "", "", domain.ErrUnavailable
	}
	staff, class, err := s.ReceiptNames(ctx, out.Staff, out.Class, out.On)
	if err != nil {
		return "", "", fmt.Errorf("receipt names: %w", err)
	}
	if staff == "" || out.Class != (value.ID{}) && class == "" {
		return "", "", domain.ErrUnavailable
	}
	return staff, class, nil
}
