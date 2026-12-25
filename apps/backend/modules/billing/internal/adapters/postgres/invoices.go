package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Invoices is the PostgreSQL application.InvoiceStore.
type Invoices struct {
	Pool    *pgxpool.Pool
	Console db.ConsolePool
	Audit   audit.Service
}

var _ application.InvoiceStore = (*Invoices)(nil)

// invoiceRows works out what is paid and the state of every invoice the caller may read. $1 is today.
const invoiceRows = `WITH bill AS (
 SELECT i.*, coalesce((SELECT sum(p.amount) FROM billing.invoice_payment p WHERE p.invoice_id = i.id), 0)::bigint AS paid
 FROM billing.invoice i), stated AS (
 SELECT *, CASE WHEN cancelled_at IS NOT NULL THEN 'cancelled' WHEN paid >= total THEN 'paid' WHEN due_on < $1::date THEN 'overdue'
  WHEN paid > 0 THEN 'partial' ELSE 'open' END AS state FROM bill)
SELECT id, number, foundation_id, foundation_name, agreement_id, reference, plan_name, unit_ids, from_month, to_month, issued_on, due_on,
 total, paid, state, created_at, cancelled_at, cancel_reason FROM stated `

func scanInvoice(row pgx.Row) (domain.Invoice, error) {
	var i domain.Invoice
	err := row.Scan(&i.ID, &i.Number, &i.FoundationID, &i.FoundationName, &i.AgreementID, &i.Reference, &i.PlanName, &i.Units, &i.FromMonth, &i.ToMonth,
		&i.IssuedOn, &i.DueOn, &i.Total, &i.Paid, &i.State, &i.CreatedAt, &i.CancelledAt, &i.CancelReason)
	return i, err //nolint:wrapcheck // The callers say what they were reading.
}

// read runs a batch in the scope of ctx: the console login for staff of Cendekia, else the school's own rows.
func (r *Invoices) read(ctx context.Context, fn func(*pgx.Batch)) error {
	if tenancy.IsConsole(ctx) {
		return inConsoleBatch(ctx, r.Console, fn)
	}
	return db.InTenantBatch(ctx, r.Pool, fn)
}

func (r *Invoices) List(ctx context.Context, f application.InvoiceFilter) (domain.InvoicePage, error) {
	page := domain.InvoicePage{Items: []domain.Invoice{}}
	var after *value.ID
	if f.Cursor != "" {
		id, err := value.ParseID(f.Cursor)
		if err != nil {
			return page, domain.ErrInvalidCursor
		}
		after = &id
	}
	err := r.read(ctx, func(b *pgx.Batch) {
		b.Queue(invoiceRows+`WHERE ($2 = '' OR state = $2) AND ($3::uuid IS NULL OR foundation_id = $3) AND ($4::uuid IS NULL OR id < $4)
ORDER BY id DESC LIMIT $5`, f.Today, f.State, f.Foundation, after, f.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				i, err := scanInvoice(rows)
				if err != nil {
					return err
				}
				page.Items = append(page.Items, i)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return page, fmt.Errorf("list invoices: %w", err)
	}
	if len(page.Items) > f.Limit {
		page.Items = page.Items[:f.Limit]
		page.NextCursor = page.Items[f.Limit-1].ID.String()
	}
	return page, nil
}

func (r *Invoices) Get(ctx context.Context, id value.ID, today value.Date) (domain.Invoice, error) {
	var out domain.Invoice
	var lines []domain.InvoiceLine
	var payments []domain.InvoicePayment
	err := r.read(ctx, func(b *pgx.Batch) {
		b.Queue(`SELECT kind, unit_id, coalesce(unit_name, ''), month, coalesce(days, 0), coalesce(student_days, 0), coalesce(rate, 0), coalesce(multiplier_bp, 0), amount
FROM billing.invoice_line WHERE invoice_id = $1 ORDER BY position`, id).Query(func(rows pgx.Rows) error {
			var err error
			lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.InvoiceLine, error) {
				var l domain.InvoiceLine
				err := row.Scan(&l.Kind, &l.Unit, &l.UnitName, &l.Month, &l.Days, &l.StudentDays, &l.Rate, &l.MultiplierBP, &l.Amount)
				return l, err //nolint:wrapcheck // Get says what was read.
			})
			return err //nolint:wrapcheck // Get says what was read.
		})
		b.Queue(`SELECT id, amount, received_on, bank_reference, reverses, reason, recorded_at FROM billing.invoice_payment
WHERE invoice_id = $1 ORDER BY recorded_at, id`, id).Query(func(rows pgx.Rows) error {
			var err error
			payments, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.InvoicePayment, error) {
				var p domain.InvoicePayment
				err := row.Scan(&p.ID, &p.Amount, &p.ReceivedOn, &p.BankReference, &p.Reverses, &p.Reason, &p.RecordedAt)
				return p, err //nolint:wrapcheck // Get says what was read.
			})
			return err //nolint:wrapcheck // Get says what was read.
		})
		b.Queue(invoiceRows+`WHERE id = $2`, today, id).QueryRow(func(row pgx.Row) error {
			var err error
			out, err = scanInvoice(row)
			return err
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, domain.ErrInvoiceNotFound
	}
	if err != nil {
		return out, fmt.Errorf("read invoice: %w", err)
	}
	out.Lines, out.Payments = lines, payments
	return out, nil
}

// onboardingBilled asks whether an invoice that still counts carries the onboarding fee of agreement $1.
const onboardingBilled = `EXISTS (SELECT FROM billing.invoice i JOIN billing.invoice_line l ON l.invoice_id = i.id
WHERE i.agreement_id = $1 AND i.cancelled_at IS NULL AND l.kind = 'onboarding')`

func (r *Invoices) History(ctx context.Context, agreement value.ID) ([]value.Date, bool, error) {
	var billed []value.Date
	var onboarded bool
	err := inConsoleBatch(ctx, r.Console, func(b *pgx.Batch) {
		b.Queue(`SELECT month FROM billing.invoice_month WHERE agreement_id = $1`, agreement).Query(func(rows pgx.Rows) error {
			var err error
			billed, err = pgx.CollectRows(rows, pgx.RowTo[value.Date])
			return err //nolint:wrapcheck // History says what was read.
		})
		b.Queue("SELECT "+onboardingBilled, agreement).QueryRow(func(row pgx.Row) error { return row.Scan(&onboarded) })
	})
	if err != nil {
		return nil, false, fmt.Errorf("read billed months: %w", err)
	}
	return billed, onboarded, nil
}

func (r *Invoices) Issued(ctx context.Context, request application.InvoiceRequest, by, key string) (value.ID, bool, error) {
	var id value.ID
	var found bool
	err := inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		var err error
		id, found, err = issued(ctx, tx, request, by, key)
		return err
	})
	return id, found, err
}

func issued(ctx context.Context, tx pgx.Tx, want application.InvoiceRequest, by, key string) (value.ID, bool, error) {
	var id value.ID
	var got application.InvoiceRequest
	err := tx.QueryRow(ctx, `SELECT id, agreement_id, from_month, to_month FROM billing.invoice WHERE created_by = $1 AND request_key = $2`, by, key).Scan(&id, &got.Agreement, &got.From, &got.To)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return id, false, nil
	case err != nil:
		return id, false, fmt.Errorf("read request key: %w", err)
	case got != want:
		return id, false, domain.ErrKeyReused
	}
	return id, true, nil
}

// Issue takes the agreement's lock first, so two people never bill its months or its onboarding fee twice.
func (r *Invoices) Issue(ctx context.Context, in domain.Invoice, by, key string, rec domain.AuditRecord) (value.ID, error) {
	id := in.ID
	err := inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		if err := lockAgreement(ctx, tx, in.AgreementID); err != nil {
			return err
		}
		first, found, err := issued(ctx, tx, application.InvoiceRequest{Agreement: in.AgreementID, From: in.FromMonth, To: in.ToMonth}, by, key)
		if err != nil {
			return err
		}
		if found {
			id = first
			return nil
		}
		if err := stillAsPriced(ctx, tx, in); err != nil {
			return err
		}
		if err := r.insert(ctx, tx, in, by, key); err != nil {
			return err
		}
		return recordPlatformAudit(ctx, tx, r.Audit, rec)
	})
	return id, err
}

// lockAgreement lets one transaction at a time change what has been billed of an agreement.
func lockAgreement(ctx context.Context, tx pgx.Tx, agreement value.ID) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "invoice:"+agreement.String()); err != nil {
		return fmt.Errorf("lock agreement: %w", err)
	}
	return nil
}

// stillAsPriced looks once more under the lock: the lines were priced before it, and another invoice may have taken a
// month or the onboarding fee since, and a cancelled one may have given the fee back.
func stillAsPriced(ctx context.Context, tx pgx.Tx, in domain.Invoice) error {
	var month, onboarded bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM billing.invoice_month WHERE agreement_id = $1 AND month = ANY($2)), `+onboardingBilled,
		in.AgreementID, domain.Months(in.FromMonth, in.ToMonth)).Scan(&month, &onboarded); err != nil {
		return fmt.Errorf("check billed months: %w", err)
	}
	if month {
		return domain.ErrMonthBilled
	}
	if onboarded != in.Onboarded {
		return domain.ErrUsageChanged
	}
	return nil
}

func (*Invoices) insert(ctx context.Context, tx pgx.Tx, in domain.Invoice, by, key string) error {
	var last int32
	year := in.IssuedOn.MidnightUTC().Year()
	if err := tx.QueryRow(ctx, `INSERT INTO billing.invoice_counter (year, last) VALUES ($1, 1)
ON CONFLICT (year) DO UPDATE SET last = invoice_counter.last + 1 RETURNING last`, year).Scan(&last); err != nil {
		return fmt.Errorf("take invoice number: %w", err)
	}
	number := fmt.Sprintf("CDK-%d-%04d", year, last)
	if _, err := tx.Exec(ctx, `INSERT INTO billing.invoice (id, number, foundation_id, foundation_name, agreement_id, reference, plan_name, unit_ids, from_month,
 to_month, issued_on, due_on, total, created_by, request_key, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`, in.ID, number, in.FoundationID, in.FoundationName, in.AgreementID, in.Reference,
		in.PlanName, in.Units, in.FromMonth, in.ToMonth, in.IssuedOn, in.DueOn, int64(in.Total), by, key, in.CreatedAt); err != nil {
		return fmt.Errorf("save invoice: %w", err)
	}
	b := &pgx.Batch{}
	for i, l := range in.Lines {
		b.Queue(`INSERT INTO billing.invoice_line (invoice_id, position, kind, unit_id, unit_name, month, days, student_days, rate, multiplier_bp, amount)
VALUES ($1, $2, $3, $4, nullif($5, ''), $6, nullif($7, 0), CASE WHEN $3 = 'usage' THEN $8::bigint END, CASE WHEN $3 = 'usage' THEN $9::bigint END,
 CASE WHEN $3 = 'usage' THEN $10::integer END, $11)`, in.ID, i+1, l.Kind, l.Unit, l.UnitName, l.Month, l.Days, l.StudentDays, int64(l.Rate), l.MultiplierBP, int64(l.Amount))
	}
	for _, month := range domain.Months(in.FromMonth, in.ToMonth) {
		b.Queue(`INSERT INTO billing.invoice_month (agreement_id, month, invoice_id) VALUES ($1, $2, $3)`, in.AgreementID, month, in.ID)
	}
	err := tx.SendBatch(ctx, b).Close()
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.ConstraintName == "invoice_month_pkey" {
		return domain.ErrMonthBilled
	}
	if err != nil {
		return fmt.Errorf("save invoice lines: %w", err)
	}
	return nil
}

// locked holds the invoice until the transaction ends and answers what is still due.
func locked(ctx context.Context, tx pgx.Tx, id value.ID) (value.Rupiah, bool, error) {
	var total, paid value.Rupiah
	var cancelled bool
	err := tx.QueryRow(ctx, `SELECT total, cancelled_at IS NOT NULL FROM billing.invoice WHERE id = $1 FOR UPDATE`, id).Scan(&total, &cancelled)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, domain.ErrInvoiceNotFound
	}
	if err != nil {
		return 0, false, fmt.Errorf("lock invoice: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM billing.invoice_payment WHERE invoice_id = $1`, id).Scan(&paid); err != nil {
		return 0, false, fmt.Errorf("add up payments: %w", err)
	}
	if cancelled {
		return 0, paid != 0, domain.ErrInvoiceCancelled
	}
	return total - paid, paid != 0, nil
}

func (r *Invoices) Cancel(ctx context.Context, id value.ID, reason, by string, now time.Time, rec domain.AuditRecord) error {
	return inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		var agreement value.ID
		err := tx.QueryRow(ctx, `SELECT agreement_id FROM billing.invoice WHERE id = $1`, id).Scan(&agreement)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvoiceNotFound
		}
		if err != nil {
			return fmt.Errorf("read agreement of invoice: %w", err)
		}
		if err := lockAgreement(ctx, tx, agreement); err != nil {
			return err
		}
		_, paid, err := locked(ctx, tx, id)
		if err != nil {
			return err
		}
		if paid {
			return domain.ErrInvoicePaid
		}
		if _, err := tx.Exec(ctx, `UPDATE billing.invoice SET cancelled_at = $2, cancelled_by = $3, cancel_reason = $4 WHERE id = $1`, id, now, by, reason); err != nil {
			return fmt.Errorf("cancel invoice: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM billing.invoice_month WHERE invoice_id = $1`, id); err != nil {
			return fmt.Errorf("free billed months: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.Audit, rec)
	})
}

func (r *Invoices) Pay(ctx context.Context, p application.Payment, rec domain.AuditRecord) error {
	return inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		due, _, err := locked(ctx, tx, p.Invoice)
		if errors.Is(err, domain.ErrInvoiceNotFound) {
			return err
		}
		if seen, keyErr := repeated(ctx, tx, p); seen || keyErr != nil {
			return keyErr
		}
		if err != nil {
			return err
		}
		if p.Amount > due {
			return domain.ErrPaymentExceedsDue
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM billing.invoice_payment p WHERE p.invoice_id = $1 AND p.bank_reference = $2 AND p.reverses IS NULL
 AND NOT EXISTS (SELECT FROM billing.invoice_payment r WHERE r.reverses = p.id))`, p.Invoice, p.BankReference).Scan(&used); err != nil {
			return fmt.Errorf("read bank reference: %w", err)
		}
		if used {
			return domain.ErrBankReferenceUsed
		}
		if err := addPayment(ctx, tx, p); err != nil {
			return err
		}
		return recordPlatformAudit(ctx, tx, r.Audit, rec)
	})
}

func (r *Invoices) Reverse(ctx context.Context, p application.Payment, rec domain.AuditRecord) error {
	return inConsoleTx(ctx, r.Console, func(tx pgx.Tx) error {
		if _, _, err := locked(ctx, tx, p.Invoice); err != nil {
			return err
		}
		if seen, err := repeated(ctx, tx, p); seen || err != nil {
			return err
		}
		var reversed bool
		err := tx.QueryRow(ctx, `SELECT -p.amount, p.received_on, p.bank_reference, EXISTS (SELECT FROM billing.invoice_payment r WHERE r.reverses = p.id)
FROM billing.invoice_payment p WHERE p.id = $1 AND p.invoice_id = $2 AND p.reverses IS NULL`, p.Reverses, p.Invoice).Scan(&p.Amount, &p.ReceivedOn, &p.BankReference, &reversed)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPaymentNotFound
		}
		if err != nil {
			return fmt.Errorf("read payment: %w", err)
		}
		if reversed {
			return domain.ErrPaymentReversed
		}
		if err := addPayment(ctx, tx, p); err != nil {
			return err
		}
		return recordPlatformAudit(ctx, tx, r.Audit, rec)
	})
}

// repeated tells whether this request was already carried out. Another request under the same key is refused.
func repeated(ctx context.Context, tx pgx.Tx, p application.Payment) (bool, error) {
	var same bool
	err := tx.QueryRow(ctx, `SELECT invoice_id = $3 AND reverses IS NOT DISTINCT FROM $4 AND ($4::uuid IS NOT NULL OR (amount = $5 AND bank_reference = $6 AND received_on = $7))
FROM billing.invoice_payment WHERE recorded_by = $1 AND request_key = $2`, p.RecordedBy, p.Key, p.Invoice, p.Reverses, int64(p.Amount), p.BankReference, p.ReceivedOn).Scan(&same)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read request key: %w", err)
	case !same:
		return false, domain.ErrKeyReused
	}
	return true, nil
}

func addPayment(ctx context.Context, tx pgx.Tx, p application.Payment) error {
	_, err := tx.Exec(ctx, `INSERT INTO billing.invoice_payment (id, invoice_id, amount, received_on, bank_reference, reverses, reason, recorded_by, request_key, recorded_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, p.ID, p.Invoice, int64(p.Amount), p.ReceivedOn, p.BankReference, p.Reverses, p.Reason, p.RecordedBy, p.Key, p.RecordedAt)
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.ConstraintName == "invoice_payment_recorded_by_request_key_key" {
		return domain.ErrKeyReused // Another invoice took the key while this request ran.
	}
	if err != nil {
		return fmt.Errorf("save payment: %w", err)
	}
	return nil
}
