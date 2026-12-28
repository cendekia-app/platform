// Package postgres is finance's PostgreSQL adapter: it implements the application
// ports with the SQL in queries.sql under row-level security. Every method
// costs one network round trip: db.InTenantBatch sends the unit's set_config
// and the statement together, and Postgres runs them as one transaction.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// SavingsRepository is the PostgreSQL application.SavingsRepository.
type SavingsRepository struct {
	Console   db.ConsolePool
	Region    func(context.Context, value.ID) (string, error)
	Audit     audit.Service
	Documents document.UploadClaimer
	pool      *pgxpool.Pool
	clock     value.Clock
	Pending   PendingCheck
	// Week returns the unit's school weekdays (ISO, 1 is Monday); nil means the default.
	Week func(context.Context, value.Date) ([]int32, error)
}

var _ application.SavingsRepository = (*SavingsRepository)(nil)

// NewSavingsRepository returns a SavingsRepository backed by finance's pool.
func NewSavingsRepository(pool *pgxpool.Pool, clock value.Clock) *SavingsRepository {
	return &SavingsRepository{pool: pool, clock: clock}
}

// book returns a ledger book that dates postings by the unit's school week (FR-018).
func (r *SavingsRepository) book() *ledger.Book {
	b := ledger.NewBook(r.pool, r.clock)
	b.SetNextPostingDay(func(ctx context.Context, locked value.Date) (value.Date, error) {
		var week []int32
		if r.Week != nil {
			var err error
			week, err = r.Week(ctx, locked)
			if err != nil {
				return value.Date{}, fmt.Errorf("next posting day: %w", err)
			}
		}
		return domain.NextSchoolDay(locked, week), nil
	})
	return b
}

// Account implements application.SavingsRepository.
func (r *SavingsRepository) Account(ctx context.Context, id value.ID) (domain.Account, error) {
	var row GetAccountRow
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(getAccount, id).QueryRow(func(r pgx.Row) error {
			return r.Scan(&row.ID, &row.StudentID, &row.Balance, &row.Linked)
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, err
	}
	if _, err := ledger.ExactSum(0, value.Rupiah(row.Balance)); err != nil {
		return domain.Account{}, err
	}
	return domain.Account{ID: row.ID, StudentID: row.StudentID, Balance: value.Rupiah(row.Balance), Linked: row.Linked}, nil
}

// EnsureAccounts implements application.SavingsRepository in one round trip.
func (r *SavingsRepository) EnsureAccounts(ctx context.Context, accounts []domain.Account) (int, error) {
	ids := make([]value.ID, len(accounts))
	studentIDs := make([]value.ID, len(accounts))
	for i, a := range accounts {
		ids[i], studentIDs[i] = a.ID, a.StudentID
	}
	var created int64
	err := r.clearedBatch(ctx, r.pool, value.Today(r.clock), func(b *pgx.Batch) {
		b.Queue(ensureAccounts, ids, studentIDs).QueryRow(func(r pgx.Row) error {
			return r.Scan(&created)
		})
	})
	if err != nil {
		return 0, fmt.Errorf("ensure accounts: %w", err)
	}
	return int(created), nil
}

// RecordDeposit implements application.SavingsRepository. The whole deposit (balances,
// entries, idempotency key and the domain.DepositCreated outbox event) is one
// statement, so its cost does not grow with the number of lines.
func (r *SavingsRepository) RecordDeposit(ctx context.Context, d domain.CollectiveDeposit) (value.ID, bool, error) {
	p := RecordDepositParams{
		EntryIds:   make([]value.ID, len(d.Lines)),
		AccountIds: make([]value.ID, len(d.Lines)),
		Amounts:    make([]int64, len(d.Lines)),
		Key:        d.Key,
		BatchID:    value.NewID(),
		Note:       pgtype.Text{String: d.Note, Valid: d.Note != ""},
		EventID:    value.NewID(),
		EventName:  domain.DepositCreated,
		OccurredAt: pgtype.Timestamptz{Time: r.clock.Now(), Valid: true},
	}
	for i, l := range d.Lines {
		p.EntryIds[i], p.AccountIds[i], p.Amounts[i] = value.NewID(), l.AccountID, int64(l.Amount)
	}
	payload, err := json.Marshal(domain.DepositCreatedV1{SchemaVersion: 1, BatchID: p.BatchID, Total: d.Total(), Count: len(d.Lines)})
	if err != nil {
		return value.ID{}, false, fmt.Errorf("deposit event: %w", err)
	}
	p.Payload = payload

	var row RecordDepositRow
	err = r.clearedBatch(ctx, r.pool, value.Today(r.clock), func(b *pgx.Batch) {
		b.Queue(recordDeposit,
			p.EntryIds, p.AccountIds, p.Amounts, p.Key, p.Note, p.BatchID,
			p.EventID, p.EventName, p.OccurredAt, p.Payload,
		).QueryRow(func(r pgx.Row) error {
			return r.Scan(&row.Ok, &row.BatchID, &row.Replayed, &row.BodyMatches, &row.Written, &row.Events)
		})
	})
	switch {
	case err != nil:
		return value.ID{}, false, fmt.Errorf("record deposit: %w", err)
	case row.Replayed && !row.BodyMatches:
		return value.ID{}, false, domain.ErrIdempotencyKeyReused
	case row.Replayed:
		return row.BatchID, true, nil
	case !row.Ok:
		return value.ID{}, false, domain.ErrAccountNotFound
	case row.Written != int64(len(d.Lines)) || row.Events != 1:
		// A concurrent request claimed the same key between our snapshot and our insert.
		return value.ID{}, false, fmt.Errorf("record deposit: key %q claimed concurrently, retry", d.Key)
	}
	return row.BatchID, false, nil
}
