package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const (
	billingSchema       = "billing"
	creditToppedUpEvent = "billing.credit_topped_up"
	creditLowEvent      = "billing.credit_low"
)

type creditToppedUpPayload struct {
	FoundationID value.ID     `json:"foundation_id"`
	EntryID      value.ID     `json:"entry_id"`
	FundingID    value.ID     `json:"funding_id"`
	Amount       value.Rupiah `json:"amount"`
	BalanceAfter value.Rupiah `json:"balance_after"`
}

type creditLowPayload struct {
	FoundationID value.ID     `json:"foundation_id"`
	Available    value.Rupiah `json:"available"`
	Threshold    value.Rupiah `json:"threshold"`
}

// TopUps is the PostgreSQL implementation of application.TopUpRepository.
type TopUps struct {
	pool    *pgxpool.Pool
	console db.ConsolePool
	audit   audit.Service
}

var _ application.TopUpRepository = (*TopUps)(nil)

func NewTopUps(pool *pgxpool.Pool, console db.ConsolePool, auditSvc audit.Service) *TopUps {
	return &TopUps{pool: pool, console: console, audit: auditSvc}
}

type timeIDCursor struct {
	ts time.Time
	id value.ID
}

func encodeTimeIDCursor(ts time.Time, id value.ID) string {
	raw := ts.UTC().Format(time.RFC3339Nano) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeTimeIDCursor(s string) (timeIDCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return timeIDCursor{}, domain.ErrInvalidCursor
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 2 {
		return timeIDCursor{}, domain.ErrInvalidCursor
	}
	ts, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return timeIDCursor{}, domain.ErrInvalidCursor
	}
	id, err := value.ParseID(parts[1])
	if err != nil {
		return timeIDCursor{}, domain.ErrInvalidCursor
	}
	return timeIDCursor{ts: ts, id: id}, nil
}

func scanTopUpRequest(row pgx.Row) (domain.TopUpRequest, error) {
	var r domain.TopUpRequest
	var decidedBy, rejectReason *string
	var decidedAt *time.Time
	var fundingID *value.ID
	var receivedAmount *int64
	var receivedOn *value.Date
	err := row.Scan(
		&r.ID, &r.FoundationID, &r.UnitID, &r.Reference, &r.Amount, &r.Status,
		&r.RequestedBy, &r.RequestedAt, &decidedBy, &decidedAt, &fundingID,
		&receivedAmount, &receivedOn, &rejectReason, &r.Version,
	)
	if err != nil {
		return domain.TopUpRequest{}, fmt.Errorf("scan topup_request: %w", err)
	}
	if decidedBy != nil {
		r.DecidedBy = *decidedBy
	}
	r.DecidedAt = decidedAt
	r.FundingID = fundingID
	if receivedAmount != nil {
		v := value.Rupiah(*receivedAmount)
		r.ReceivedAmount = &v
	}
	r.ReceivedOn = receivedOn
	if rejectReason != nil {
		r.RejectReason = *rejectReason
	}
	return r, nil
}

// ListTenantTopUpRequests lists the calling foundation's requests newest first, then ID.
// Uses credit_entry (not credit_funding) for receivedAmount because cendekia_app has no access to credit_funding.
func (r *TopUps) ListTenantTopUpRequests(ctx context.Context, status, cursor string, limit int) (domain.TopUpRequestPage, error) {
	var cur *timeIDCursor
	if cursor != "" {
		parsed, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return domain.TopUpRequestPage{}, err
		}
		cur = &parsed
	}
	items := make([]domain.TopUpRequest, 0, limit)
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		var sb strings.Builder
		sb.WriteString(`
SELECT r.id, r.foundation_id, r.unit_id, r.reference, r.amount, r.status,
       r.requested_by, r.requested_at, r.decided_by, r.decided_at, r.funding_id,
       e.amount AS received_amount, NULL::date AS received_on, r.reject_reason, r.version
FROM billing.topup_request r
LEFT JOIN billing.credit_entry e
  ON r.funding_id IS NOT NULL AND e.kind = 'topup' AND e.source = 'console.topup' AND e.source_ref = r.funding_id::text
WHERE 1 = 1`)
		var args []any
		if status != "" {
			args = append(args, status)
			fmt.Fprintf(&sb, " AND r.status = $%d", len(args))
		}
		if cur != nil {
			args = append(args, cur.ts, cur.id)
			fmt.Fprintf(&sb, " AND (r.requested_at < $%d OR (r.requested_at = $%d AND r.id < $%d))", len(args)-1, len(args)-1, len(args))
		}
		args = append(args, limit+1)
		fmt.Fprintf(&sb, " ORDER BY r.requested_at DESC, r.id DESC LIMIT $%d", len(args))

		b.Queue(sb.String(), args...).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				item, err := scanTopUpRequest(rows)
				if err != nil {
					return err
				}
				items = append(items, item)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return domain.TopUpRequestPage{}, fmt.Errorf("list tenant top-up requests: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		nextCursor = encodeTimeIDCursor(last.RequestedAt, last.ID)
	}
	return domain.TopUpRequestPage{Items: items, NextCursor: nextCursor}, nil
}

// CreateTopUpRequest opens the foundation's wallet if absent (FR-006), enforces the
// 3-pending limit under a foundation advisory lock (FR-014), inserts the request
// without passing unit_id/foundation_id, and audits in the same transaction.
func (r *TopUps) CreateTopUpRequest(ctx context.Context, req domain.TopUpRequest, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return domain.TopUpRequest{}, tenancy.ErrForbidden
	}
	if scope.Foundation == (value.ID{}) {
		return domain.TopUpRequest{}, domain.ErrFoundationNotFound
	}
	var created domain.TopUpRequest
	err := inTenantTx(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('billing.topup_request:' || tenancy.current_foundation()::text))`); err != nil {
			return fmt.Errorf("lock foundation top-up queue: %w", err)
		}
		// The queue lock above serializes retries, so a stored key is always visible here.
		first, err := scanTopUpRequest(tx.QueryRow(ctx, `
SELECT id, foundation_id, unit_id, reference, amount, status,
       requested_by, requested_at, decided_by, decided_at, funding_id,
       NULL::bigint, NULL::date, reject_reason, version
FROM billing.topup_request WHERE unit_id = tenancy.current_unit() AND requested_by = $1 AND request_key = $2`, req.RequestedBy, req.RequestKey))
		if err == nil {
			if first.Amount != req.Amount {
				return domain.ErrKeyReused
			}
			created = first
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read top-up request key: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO billing.credit_wallet (id) VALUES ($1) ON CONFLICT (foundation_id) DO NOTHING`, value.NewID()); err != nil {
			return fmt.Errorf("ensure credit wallet: %w", err)
		}
		var pending int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM billing.topup_request WHERE status = 'pending'`).Scan(&pending); err != nil {
			return fmt.Errorf("count pending top-up requests: %w", err)
		}
		if pending >= domain.MaxPendingTopUpRequests {
			return domain.ErrTooManyPendingTopUps
		}
		row := tx.QueryRow(ctx, `
INSERT INTO billing.topup_request (id, reference, amount, requested_by, requested_at, request_key)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, foundation_id, unit_id, reference, amount, status,
          requested_by, requested_at, decided_by, decided_at, funding_id,
          NULL::bigint, NULL::date, reject_reason, version`,
			req.ID, req.Reference, int64(req.Amount), req.RequestedBy, req.RequestedAt, req.RequestKey,
		)
		created, err = scanTopUpRequest(row)
		if err != nil {
			return fmt.Errorf("insert topup_request: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	return created, nil
}

// CancelTopUpRequest marks a pending request of the calling unit as cancelled (FR-015).
func (r *TopUps) CancelTopUpRequest(ctx context.Context, id value.ID, decidedBy string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return domain.TopUpRequest{}, tenancy.ErrForbidden
	}
	if scope.Foundation == (value.ID{}) {
		return domain.TopUpRequest{}, domain.ErrTopUpRequestNotFound
	}
	var updated domain.TopUpRequest
	err := inTenantTx(ctx, r.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
UPDATE billing.topup_request
SET status = 'cancelled', decided_by = $1, decided_at = $2, version = version + 1
WHERE id = $3 AND status = 'pending'
RETURNING id, foundation_id, unit_id, reference, amount, status,
          requested_by, requested_at, decided_by, decided_at, funding_id,
          NULL::bigint, NULL::date, reject_reason, version`,
			decidedBy, now, id,
		)
		var err error
		updated, err = scanTopUpRequest(row)
		if errors.Is(err, pgx.ErrNoRows) {
			var status string
			var unitID value.ID
			checkErr := tx.QueryRow(ctx, `SELECT status, unit_id FROM billing.topup_request WHERE id = $1`, id).Scan(&status, &unitID)
			if errors.Is(checkErr, pgx.ErrNoRows) || (checkErr == nil && unitID != scope.Unit) {
				return domain.ErrTopUpRequestNotFound
			}
			if checkErr != nil {
				return fmt.Errorf("check topup_request status: %w", checkErr)
			}
			return domain.ErrTopUpAlreadyDecided
		}
		if err != nil {
			return fmt.Errorf("cancel topup_request: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	return updated, nil
}

// ListConsoleTopUpRequests lists requests oldest first, then ID, filtered by status and optional foundationId.
func (r *TopUps) ListConsoleTopUpRequests(ctx context.Context, status string, foundationID *value.ID, cursor string, limit int) (domain.TopUpRequestPage, error) {
	var cur *timeIDCursor
	if cursor != "" {
		parsed, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return domain.TopUpRequestPage{}, err
		}
		cur = &parsed
	}
	items := make([]domain.TopUpRequest, 0, limit)
	err := inConsoleBatch(ctx, r.console, func(b *pgx.Batch) {
		var sb strings.Builder
		sb.WriteString(`
SELECT r.id, r.foundation_id, r.unit_id, r.reference, r.amount, r.status,
       r.requested_by, r.requested_at, r.decided_by, r.decided_at, r.funding_id,
       f.received_amount, f.received_on, r.reject_reason, r.version
FROM billing.topup_request r
LEFT JOIN billing.credit_funding f ON f.id = r.funding_id
WHERE r.status = $1`)
		args := []any{status}
		if foundationID != nil {
			args = append(args, *foundationID)
			fmt.Fprintf(&sb, " AND r.foundation_id = $%d", len(args))
		}
		if cur != nil {
			args = append(args, cur.ts, cur.id)
			fmt.Fprintf(&sb, " AND (r.requested_at > $%d OR (r.requested_at = $%d AND r.id > $%d))", len(args)-1, len(args)-1, len(args))
		}
		args = append(args, limit+1)
		fmt.Fprintf(&sb, " ORDER BY r.requested_at ASC, r.id ASC LIMIT $%d", len(args))

		b.Queue(sb.String(), args...).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				item, err := scanTopUpRequest(rows)
				if err != nil {
					return err
				}
				items = append(items, item)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return domain.TopUpRequestPage{}, fmt.Errorf("list console top-up requests: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		nextCursor = encodeTimeIDCursor(last.RequestedAt, last.ID)
	}
	return domain.TopUpRequestPage{Items: items, NextCursor: nextCursor}, nil
}

// VerifyTopUpRequest locks the request row FOR UPDATE, inserts credit_funding, marks
// the request verified, appends one topup credit_entry, resets low_alerted if recovered,
// publishes billing.credit_topped_up, and records the platform audit entry in one tx.
func (r *TopUps) VerifyTopUpRequest(
	ctx context.Context,
	id, fundingID, entryID value.ID,
	amount value.Rupiah,
	bankRef string,
	receivedOn value.Date,
	actor string,
	now time.Time,
	rec domain.AuditRecord,
) (domain.TopUpRequest, error) {
	var updated domain.TopUpRequest
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		var foundationID value.ID
		var status string
		if err := tx.QueryRow(ctx, `SELECT foundation_id, status FROM billing.topup_request WHERE id = $1 FOR UPDATE`, id).Scan(&foundationID, &status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrTopUpRequestNotFound
			}
			return fmt.Errorf("lock topup_request: %w", err)
		}
		if status != domain.TopUpStatusPending {
			return domain.ErrTopUpAlreadyDecided
		}
		walletID, err := ensureConsoleWallet(ctx, tx, foundationID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO billing.credit_funding (id, foundation_id, bank_reference, received_amount, received_on, topup_request_id, recorded_by, recorded_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			fundingID, foundationID, bankRef, int64(amount), receivedOn, id, actor, now,
		); err != nil {
			if mapped := mapFundingConflict(err); mapped != nil {
				return mapped
			}
			return fmt.Errorf("insert credit_funding: %w", err)
		}
		row := tx.QueryRow(ctx, `
UPDATE billing.topup_request
SET status = 'verified', decided_by = $1, decided_at = $2, funding_id = $3, version = version + 1
WHERE id = $4 AND status = 'pending'
RETURNING id, foundation_id, unit_id, reference, amount, status,
          requested_by, requested_at, decided_by, decided_at, funding_id,
          $5::bigint, $6::date, reject_reason, version`,
			actor, now, fundingID, id, int64(amount), receivedOn,
		)
		updated, err = scanTopUpRequest(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrTopUpAlreadyDecided
		}
		if err != nil {
			return fmt.Errorf("verify topup_request: %w", err)
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO billing.credit_entry (id, foundation_id, wallet_id, unit_id, kind, amount, source, source_ref, created_by, created_at)
VALUES ($1, $2, $3, NULL, 'topup', $4, 'console.topup', $5, $6, $7)`,
			entryID, foundationID, walletID, int64(amount), fundingID.String(), actor, now,
		); err != nil {
			return fmt.Errorf("insert topup credit_entry: %w", err)
		}
		balanceAfter, err := syncWalletAlertAfterFunding(ctx, tx, walletID)
		if err != nil {
			return err
		}
		if err := publishToppedUp(ctx, tx, foundationID, entryID, fundingID, amount, balanceAfter, now); err != nil {
			return err
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	return updated, nil
}

// RejectTopUpRequest locks the request row FOR UPDATE, marks it rejected without
// changing any balance, and records the platform audit entry in one tx.
func (r *TopUps) RejectTopUpRequest(ctx context.Context, id value.ID, reason, actor string, now time.Time, rec domain.AuditRecord) (domain.TopUpRequest, error) {
	var updated domain.TopUpRequest
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM billing.topup_request WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrTopUpRequestNotFound
			}
			return fmt.Errorf("lock topup_request: %w", err)
		}
		if status != domain.TopUpStatusPending {
			return domain.ErrTopUpAlreadyDecided
		}
		row := tx.QueryRow(ctx, `
UPDATE billing.topup_request
SET status = 'rejected', decided_by = $1, decided_at = $2, reject_reason = $3, version = version + 1
WHERE id = $4 AND status = 'pending'
RETURNING id, foundation_id, unit_id, reference, amount, status,
          requested_by, requested_at, decided_by, decided_at, funding_id,
          NULL::bigint, NULL::date, reject_reason, version`,
			actor, now, reason, id,
		)
		var err error
		updated, err = scanTopUpRequest(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrTopUpAlreadyDecided
		}
		if err != nil {
			return fmt.Errorf("reject topup_request: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.TopUpRequest{}, err
	}
	return updated, nil
}

// CreateDirectTopUp records a bank transfer without a request (FR-018, FR-018a).
func (r *TopUps) CreateDirectTopUp(
	ctx context.Context,
	foundationID, fundingID, entryID value.ID,
	amount value.Rupiah,
	bankRef string,
	receivedOn value.Date,
	actor string,
	now time.Time,
	rec domain.AuditRecord,
) (domain.CreditEntry, error) {
	var entry domain.CreditEntry
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		walletID, err := ensureConsoleWallet(ctx, tx, foundationID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO billing.credit_funding (id, foundation_id, bank_reference, received_amount, received_on, topup_request_id, recorded_by, recorded_at)
VALUES ($1, $2, $3, $4, $5, NULL, $6, $7)`,
			fundingID, foundationID, bankRef, int64(amount), receivedOn, actor, now,
		); err != nil {
			if mapped := mapFundingConflict(err); mapped != nil {
				return mapped
			}
			return fmt.Errorf("insert direct credit_funding: %w", err)
		}
		row := tx.QueryRow(ctx, `
INSERT INTO billing.credit_entry (id, foundation_id, wallet_id, unit_id, kind, amount, source, source_ref, created_by, created_at)
VALUES ($1, $2, $3, NULL, 'topup', $4, 'console.topup', $5, $6, $7)
RETURNING id, foundation_id, wallet_id, unit_id, kind, feature, quantity, amount, reservation_id, source, source_ref, reason, created_at`,
			entryID, foundationID, walletID, int64(amount), fundingID.String(), actor, now,
		)
		entry, err = scanCreditEntry(row)
		if err != nil {
			return fmt.Errorf("insert direct topup credit_entry: %w", err)
		}
		balanceAfter, err := syncWalletAlertAfterFunding(ctx, tx, walletID)
		if err != nil {
			return err
		}
		if err := publishToppedUp(ctx, tx, foundationID, entryID, fundingID, amount, balanceAfter, now); err != nil {
			return err
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.CreditEntry{}, err
	}
	return entry, nil
}

// replayAdjustment returns the entry an earlier attempt with the same key wrote, if there is one.
func replayAdjustment(ctx context.Context, tx pgx.Tx, ref string, foundationID value.ID, adj domain.AdjustmentInput) (domain.CreditEntry, bool, error) {
	e, err := scanCreditEntry(tx.QueryRow(ctx, `
SELECT id, foundation_id, wallet_id, unit_id, kind, feature, quantity, amount, reservation_id, source, source_ref, reason, created_at
FROM billing.credit_entry WHERE kind = 'adjustment' AND source = 'console.adjustment' AND source_ref = $1`, ref))
	if errors.Is(err, pgx.ErrNoRows) {
		return e, false, nil
	}
	if err != nil {
		return e, false, fmt.Errorf("read adjustment key: %w", err)
	}
	if e.FoundationID != foundationID || e.Amount != adj.Amount || e.Reason != adj.Reason {
		return e, false, domain.ErrKeyReused
	}
	return e, true, nil
}

// CreateAdjustment appends a positive or negative adjustment entry (FR-019),
// refusing any negative correction that would drive available below zero (FR-008),
// evaluating the low-balance crossing (FR-020), and recording the platform audit.
func (r *TopUps) CreateAdjustment(
	ctx context.Context,
	foundationID, entryID value.ID,
	adj domain.AdjustmentInput,
	actor string,
	now time.Time,
	rec domain.AuditRecord,
) (domain.CreditEntry, error) {
	// One actor's key names one adjustment. credit_entry's unique source reference backs this up.
	ref := fmt.Sprintf("%x", sha256.Sum256([]byte(actor+"\n"+adj.Key)))
	var entry domain.CreditEntry
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('billing.adjustment:' || $1))`, ref); err != nil {
			return fmt.Errorf("lock adjustment key: %w", err)
		}
		var replayed bool
		var err error
		if entry, replayed, err = replayAdjustment(ctx, tx, ref, foundationID, adj); err != nil || replayed {
			return err
		}
		walletID, err := ensureConsoleWallet(ctx, tx, foundationID)
		if err != nil {
			return err
		}
		row := tx.QueryRow(ctx, `
INSERT INTO billing.credit_entry (id, foundation_id, wallet_id, unit_id, kind, amount, source, source_ref, reason, created_by, created_at)
VALUES ($1, $2, $3, NULL, 'adjustment', $4, 'console.adjustment', $5, $6, $7, $8)
RETURNING id, foundation_id, wallet_id, unit_id, kind, feature, quantity, amount, reservation_id, source, source_ref, reason, created_at`,
			entryID, foundationID, walletID, int64(adj.Amount), ref, adj.Reason, actor, now,
		)
		entry, err = scanCreditEntry(row)
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && (pe.ConstraintName == "wallet_available" || pe.Code == "22003") {
				return domain.ErrAdjustmentExceedsAvailable
			}
			return fmt.Errorf("insert adjustment credit_entry: %w", err)
		}
		if adj.Amount < 0 {
			if err := checkAndPublishLowCredit(ctx, tx, walletID, foundationID, now); err != nil {
				return err
			}
		} else {
			if _, err := syncWalletAlertAfterFunding(ctx, tx, walletID); err != nil {
				return err
			}
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.CreditEntry{}, err
	}
	return entry, nil
}

// GetConsoleBalance reads a foundation's wallet, returning zero balance when none exists yet (FR-021).
func (r *TopUps) GetConsoleBalance(ctx context.Context, foundationID value.ID) (domain.CreditBalance, error) {
	var bal domain.CreditBalance
	err := inConsoleBatch(ctx, r.console, func(b *pgx.Batch) {
		b.Queue(`SELECT balance, reserved, low_balance_alert, version FROM billing.credit_wallet WHERE foundation_id = $1`, foundationID).
			QueryRow(func(row pgx.Row) error {
				return row.Scan(&bal.Balance, &bal.Reserved, &bal.LowBalanceAlert, &bal.Version)
			})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ZeroBalance(), nil
	}
	if err != nil {
		return domain.CreditBalance{}, fmt.Errorf("get console credit balance: %w", err)
	}
	bal.Available = bal.Balance - bal.Reserved
	bal.Low = bal.LowBalanceAlert > 0 && bal.Available < bal.LowBalanceAlert
	return bal, nil
}

// ListConsoleEntries lists a foundation's entries newest first, then ID, with optional filters (FR-022).
func (r *TopUps) ListConsoleEntries(ctx context.Context, foundationID value.ID, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error) {
	var cur *timeIDCursor
	if cursor != "" {
		parsed, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return domain.CreditEntryPage{}, err
		}
		cur = &parsed
	}
	items := make([]domain.CreditEntry, 0, limit)
	err := inConsoleBatch(ctx, r.console, func(b *pgx.Batch) {
		var sb strings.Builder
		sb.WriteString(`
SELECT id, foundation_id, wallet_id, unit_id, kind, feature, quantity, amount, reservation_id, source, source_ref, reason, created_at
FROM billing.credit_entry
WHERE foundation_id = $1`)
		args := []any{foundationID}
		if filter.Feature != "" {
			args = append(args, string(filter.Feature))
			fmt.Fprintf(&sb, " AND feature = $%d", len(args))
		}
		if filter.Kind != "" {
			args = append(args, filter.Kind)
			fmt.Fprintf(&sb, " AND kind = $%d", len(args))
		}
		if filter.From != nil {
			args = append(args, *filter.From)
			fmt.Fprintf(&sb, " AND created_at >= ($%d::date::timestamp AT TIME ZONE 'Asia/Jakarta')", len(args))
		}
		if filter.To != nil {
			args = append(args, *filter.To)
			fmt.Fprintf(&sb, " AND created_at < (($%d::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta')", len(args))
		}
		if cur != nil {
			args = append(args, cur.ts, cur.id)
			fmt.Fprintf(&sb, " AND (created_at < $%d OR (created_at = $%d AND id < $%d))", len(args)-1, len(args)-1, len(args))
		}
		args = append(args, limit+1)
		fmt.Fprintf(&sb, " ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))

		b.Queue(sb.String(), args...).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				e, err := scanCreditEntry(rows)
				if err != nil {
					return err
				}
				items = append(items, e)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return domain.CreditEntryPage{}, fmt.Errorf("list console credit entries: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		nextCursor = encodeTimeIDCursor(last.CreatedAt, last.ID)
	}
	return domain.CreditEntryPage{Items: items, NextCursor: nextCursor}, nil
}

// UpdateCreditAlert updates low_balance_alert with optimistic locking (If-Match)
// and records an atomic platform-chain audit entry (FR-020, FR-026).
func (r *TopUps) UpdateCreditAlert(ctx context.Context, foundationID value.ID, expectedVersion int32, alert value.Rupiah, auditAction string) (domain.CreditBalance, error) {
	var bal domain.CreditBalance
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		var walletID value.ID
		var balance, reserved, oldAlert value.Rupiah
		var lowAlerted bool
		var curVersion int32

		err := tx.QueryRow(ctx, `
SELECT id, balance, reserved, low_balance_alert, low_alerted, version
FROM billing.credit_wallet WHERE foundation_id = $1 FOR UPDATE`, foundationID,
		).Scan(&walletID, &balance, &reserved, &oldAlert, &lowAlerted, &curVersion)

		switch {
		case errors.Is(err, pgx.ErrNoRows):
			if expectedVersion != 1 {
				return domain.VersionConflictError{CurrentVersion: 1}
			}
			walletID = value.NewID()
			if _, err := tx.Exec(ctx, `INSERT INTO billing.credit_wallet (id, foundation_id, low_balance_alert) VALUES ($1, $2, $3)`,
				walletID, foundationID, int64(alert)); err != nil {
				return fmt.Errorf("insert credit_wallet for alert: %w", err)
			}
			if _, err := tx.Exec(ctx, `UPDATE billing.credit_wallet SET version = 2 WHERE id = $1`, walletID); err != nil {
				return fmt.Errorf("bump credit_wallet version: %w", err)
			}
			bal = domain.CreditBalance{
				Balance:         0,
				Reserved:        0,
				Available:       0,
				LowBalanceAlert: alert,
				Low:             alert > 0,
				Version:         2,
			}
		case err != nil:
			return fmt.Errorf("lock credit_wallet: %w", err)
		default:
			if curVersion != expectedVersion {
				return domain.VersionConflictError{CurrentVersion: curVersion}
			}
			available := balance - reserved
			nextLowAlerted := lowAlerted
			if lowAlerted && (alert == 0 || available >= alert) {
				nextLowAlerted = false
			}
			nextVersion := curVersion + 1
			if _, err := tx.Exec(ctx, `
UPDATE billing.credit_wallet SET low_balance_alert = $1, low_alerted = $2, version = $3 WHERE id = $4 AND version = $5`,
				int64(alert), nextLowAlerted, nextVersion, walletID, curVersion); err != nil {
				return fmt.Errorf("update credit_wallet alert: %w", err)
			}
			bal = domain.CreditBalance{
				Balance:         balance,
				Reserved:        reserved,
				Available:       available,
				LowBalanceAlert: alert,
				Low:             alert > 0 && available < alert,
				Version:         nextVersion,
			}
		}

		rec := domain.AuditRecord{
			Action:     auditAction,
			TargetType: "billing.credit_wallet",
			TargetID:   walletID,
			Changes: []domain.AuditChange{
				{Field: "foundationId", Old: foundationID.String(), New: foundationID.String()},
				{Field: "lowBalanceAlert", Old: int64(oldAlert), New: int64(alert)},
			},
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.CreditBalance{}, err
	}
	return bal, nil
}

func inTenantTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tenant tx: %w", err)
	}
	return nil
}

func ensureConsoleWallet(ctx context.Context, tx pgx.Tx, foundationID value.ID) (value.ID, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO billing.credit_wallet (id, foundation_id) VALUES ($1, $2) ON CONFLICT (foundation_id) DO NOTHING`,
		value.NewID(), foundationID); err != nil {
		return value.ID{}, fmt.Errorf("ensure console credit_wallet: %w", err)
	}
	var walletID value.ID
	if err := tx.QueryRow(ctx, `SELECT id FROM billing.credit_wallet WHERE foundation_id = $1`, foundationID).Scan(&walletID); err != nil {
		return value.ID{}, fmt.Errorf("lookup credit_wallet: %w", err)
	}
	return walletID, nil
}

func mapFundingConflict(err error) error {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23505" {
		return nil
	}
	if strings.Contains(pe.ConstraintName, "topup_request") {
		return domain.ErrTopUpAlreadyDecided
	}
	return domain.ErrBankReferenceUsed
}

func syncWalletAlertAfterFunding(ctx context.Context, tx pgx.Tx, walletID value.ID) (value.Rupiah, error) {
	var balance, reserved, threshold value.Rupiah
	var lowAlerted bool
	if err := tx.QueryRow(ctx, `SELECT balance, reserved, low_balance_alert, low_alerted FROM billing.credit_wallet WHERE id = $1`, walletID).
		Scan(&balance, &reserved, &threshold, &lowAlerted); err != nil {
		return 0, fmt.Errorf("read wallet after funding: %w", err)
	}
	if lowAlerted && (balance-reserved) >= threshold {
		if _, err := tx.Exec(ctx, `UPDATE billing.credit_wallet SET low_alerted = false WHERE id = $1`, walletID); err != nil {
			return 0, fmt.Errorf("reset low_alerted: %w", err)
		}
	}
	return balance, nil
}

func checkAndPublishLowCredit(ctx context.Context, tx pgx.Tx, walletID, foundationID value.ID, now time.Time) error {
	var available, threshold value.Rupiah
	err := tx.QueryRow(ctx, `
UPDATE billing.credit_wallet
SET low_alerted = true
WHERE id = $1 AND low_balance_alert > 0 AND (balance - reserved) < low_balance_alert AND NOT low_alerted
RETURNING (balance - reserved), low_balance_alert`, walletID).Scan(&available, &threshold)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("update low_alerted: %w", err)
	}
	ev, err := event.New(creditLowEvent, foundationID, now, creditLowPayload{
		FoundationID: foundationID,
		Available:    available,
		Threshold:    threshold,
	})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, billingSchema, ev)
}

func publishToppedUp(ctx context.Context, tx pgx.Tx, foundationID, entryID, fundingID value.ID, amount, balanceAfter value.Rupiah, now time.Time) error {
	ev, err := event.New(creditToppedUpEvent, foundationID, now, creditToppedUpPayload{
		FoundationID: foundationID,
		EntryID:      entryID,
		FundingID:    fundingID,
		Amount:       amount,
		BalanceAfter: balanceAfter,
	})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, billingSchema, ev)
}

func scanCreditEntry(row pgx.Row) (domain.CreditEntry, error) {
	var e domain.CreditEntry
	var feature, reason *string
	err := row.Scan(
		&e.ID, &e.FoundationID, &e.WalletID, &e.UnitID, &e.Kind,
		&feature, &e.Quantity, &e.Amount, &e.ReservationID,
		&e.Source, &e.SourceRef, &reason, &e.CreatedAt,
	)
	if err != nil {
		return domain.CreditEntry{}, fmt.Errorf("scan credit_entry: %w", err)
	}
	if feature != nil {
		e.Feature = domain.Feature(*feature)
	}
	if reason != nil {
		e.Reason = *reason
	}
	return e, nil
}
