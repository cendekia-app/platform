package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// CashStore shares the transaction with the ledger, outbox and audit log.
type CashStore struct {
	People interface {
		Student(context.Context, value.ID) (people.StudentInfo, error)
		GuardianAuthority(context.Context, value.ID, value.ID, value.Date) (value.ID, value.Date, *value.Date, error)
		VerifyGuardianPINFor(context.Context, value.ID, string, people.Purpose) error
	}
	Roster interface {
		StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error)
		ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error)
	}
	Settings  setting.Service
	Clearance func(context.Context, pgx.Tx, value.Date) error
	Repo      *SavingsRepository
	// Flags gates the custody writes (finance.cash_custody, default off).
	Flags Rollout
	// Can asks access whether the caller holds permission on a custody holder's record.
	Can func(ctx context.Context, permission string, holder value.ID) error
	// Numbers issues closing report numbers in the locking transaction.
	Numbers interface {
		NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
	}
	Audit       audit.Service
	Entitlement entitlement.Service
}

func (s CashStore) custodyEnabled(ctx context.Context) error {
	return s.enabled(ctx, "finance.cash_custody")
}

// dayCloseEnabled gates the close, lock and posting-date shift (finance.day_close, default off).
func (s CashStore) dayCloseEnabled(ctx context.Context) error {
	return s.enabled(ctx, "finance.day_close")
}

func (s CashStore) enabled(ctx context.Context, flag string) error {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return domain.ErrUnavailable
	}
	enabled, err := s.Flags.Enabled(ctx, flag, scope.Unit, false)
	if err != nil {
		return fmt.Errorf("read %s flag: %w", flag, err)
	}
	if !enabled {
		return domain.ErrCustodyDisabled
	}
	return nil
}

// permit applies the access relation of permission to the record's holder.
func (x *cashTx) permit(ctx context.Context, permission string, holder value.ID) error {
	if x.store.Can == nil {
		return nil
	}
	return x.store.Can(ctx, permission, holder)
}

func (s CashStore) guard(ctx context.Context, write bool) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || (write && !scope.Write) {
		return domain.ErrForbidden
	}
	if s.Entitlement == nil || (write && (s.Audit == nil || s.Clearance == nil)) {
		return domain.ErrUnavailable
	}
	return s.Entitlement.Check(ctx, "finance", write)
}

type cashTx struct {
	pgx.Tx
	store CashStore
	book  *ledger.Book
	actor domain.CashActor
	unit  value.ID
	day   value.Date
}

// All cash commands reserve the same unit-scoped key namespace as deposits.
// Serialize identical keys before checking versions, including after closure.
// shared holds the period row FOR SHARE so a daily close waits for the write; a
// command that locks the period itself passes false and takes FOR UPDATE.
func cashWrite[T any](ctx context.Context, s CashStore, a domain.CashActor, key string, cmd any, shared bool, apply func(*cashTx) (T, error)) (T, bool, error) {
	var result T
	if err := s.guard(ctx, true); err != nil {
		return result, false, err
	}
	if a.Staff == (value.ID{}) {
		return result, false, domain.ErrForbidden
	}
	scope, _ := tenancy.From(ctx)
	var replay bool
	err := s.Repo.write(ctx, func(tx pgx.Tx) error {
		x := &cashTx{Tx: tx, store: s, actor: a, unit: scope.Unit, book: s.Repo.book()}
		var digest [32]byte
		if key != "" {
			raw, err := json.Marshal([]any{a.Staff, cmd})
			if err != nil {
				return fmt.Errorf("encode cash request: %w", err)
			}
			digest = sha256.Sum256(raw)
			hit, err := x.replay(ctx, key, digest, &result)
			if err != nil || hit {
				replay = hit
				return err
			}
		}
		var err error
		if shared {
			x.day, err = x.book.OpenDayShared(ctx, tx)
		} else {
			x.day, err = x.book.OpenDay(ctx, tx)
		}
		if err != nil {
			return err
		}
		if err = s.Clearance(ctx, tx, x.day); err != nil {
			return err
		}
		result, err = apply(x)
		if err != nil || key == "" {
			return err
		}
		raw, err := json.Marshal(result)
		if err != nil {
			return fmt.Errorf("encode cash response: %w", err)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO idempotency(key,batch_id,request_hash,response) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, key, value.NewID(), digest[:], raw)
		if err != nil {
			return fmt.Errorf("store cash response: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrIdempotencyKeyReused
		}
		return nil
	})
	return result, replay, err
}

func (x *cashTx) replay(ctx context.Context, key string, digest [32]byte, result any) (bool, error) {
	if _, err := x.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text || $1,0))`, key); err != nil {
		return false, fmt.Errorf("lock submission: %w", err)
	}
	var saved, raw []byte
	err := x.QueryRow(ctx, `SELECT request_hash,response FROM idempotency WHERE key=$1`, key).Scan(&saved, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("load cash response: %w", err)
	}
	if !bytes.Equal(saved, digest[:]) {
		return false, domain.ErrIdempotencyKeyReused
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return false, fmt.Errorf("decode cash response: %w", err)
	}
	return true, nil
}

func (x *cashTx) record(ctx context.Context, kind, action string, id value.ID, from, to string, version int32) error {
	old, err := json.Marshal(from)
	if err != nil {
		return fmt.Errorf("encode prior state: %w", err)
	}
	next, err := json.Marshal(to)
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	changes := []audit.Change{{Field: "status", Old: old, New: next}}
	if version > 1 {
		changes = append(changes, audit.Change{Field: "version", Old: json.RawMessage(fmt.Sprint(version - 1)), New: json.RawMessage(fmt.Sprint(version))})
	}
	return x.store.Audit.Record(ctx, x.Tx, audit.Entry{Action: "finance." + kind + "." + action, TargetType: "finance." + kind, TargetID: id, Changes: changes})
}

func (x *cashTx) transfer(ctx context.Context, source ledger.Source, ref, from, to value.ID, amount value.Rupiah, on value.Date) (value.ID, error) {
	return x.transferWithMemo(ctx, source, ref, from, to, amount, on, "")
}
func (x *cashTx) transferWithMemo(ctx context.Context, source ledger.Source, ref, from, to value.ID, amount value.Rupiah, on value.Date, memo string) (value.ID, error) {
	if amount == 0 {
		return value.ID{}, nil
	}
	id, err := x.book.Post(ctx, x.Tx, ledger.Journal{Source: source, Memo: memo, SourceRef: ref, RecordedBy: x.actor.Staff, On: on, Postings: []ledger.Posting{{Account: from, Amount: -amount}, {Account: to, Amount: amount}}})
	var insufficient *ledger.InsufficientBalanceError
	if errors.As(err, &insufficient) {
		return id, domain.ErrCashShort
	}
	return id, err
}
