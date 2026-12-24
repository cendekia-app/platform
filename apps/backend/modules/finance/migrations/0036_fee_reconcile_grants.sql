-- +goose Up
-- The nightly job compares each unit's bills with its receivable journals (spec 0019). It reads amounts, dates and
-- links only: receipt snapshots, notes and references stay out of its reach, and the tenancy policies still apply.
GRANT SELECT (id, unit_id, posted_on, gross_amount, relief_amount, school_year_id, kind, due_on) ON fee_invoice TO cendekia_reconcile;
GRANT SELECT (id, unit_id, posted_on, amount, channel, journal_id) ON fee_payment TO cendekia_reconcile;
GRANT SELECT (unit_id, payment_id, invoice_id, amount) ON fee_payment_allocation TO cendekia_reconcile;
GRANT SELECT (unit_id, posted_on, amount, original_journal_id, correction_id) ON fee_adjustment TO cendekia_reconcile;
GRANT SELECT (unit_id, posted_on, payment_id) ON fee_applied_refund TO cendekia_reconcile;
GRANT SELECT (id, unit_id, invoice_id, kind) ON fee_correction TO cendekia_reconcile;
GRANT SELECT (id, unit_id, posted_on, amount) ON fee_contribution TO cendekia_reconcile;
GRANT SELECT (unit_id, payment_id, contribution_id, amount) ON fee_receipt TO cendekia_reconcile;
GRANT INSERT ON fee_reconciliation TO cendekia_reconcile;

-- +goose Down
REVOKE INSERT ON fee_reconciliation FROM cendekia_reconcile;
REVOKE SELECT (unit_id, payment_id, contribution_id, amount) ON fee_receipt FROM cendekia_reconcile;
REVOKE SELECT (id, unit_id, posted_on, amount) ON fee_contribution FROM cendekia_reconcile;
REVOKE SELECT (id, unit_id, invoice_id, kind) ON fee_correction FROM cendekia_reconcile;
REVOKE SELECT (unit_id, posted_on, payment_id) ON fee_applied_refund FROM cendekia_reconcile;
REVOKE SELECT (unit_id, posted_on, amount, original_journal_id, correction_id) ON fee_adjustment FROM cendekia_reconcile;
REVOKE SELECT (unit_id, payment_id, invoice_id, amount) ON fee_payment_allocation FROM cendekia_reconcile;
REVOKE SELECT (id, unit_id, posted_on, amount, channel, journal_id) ON fee_payment FROM cendekia_reconcile;
REVOKE SELECT (id, unit_id, posted_on, gross_amount, relief_amount, school_year_id, kind, due_on) ON fee_invoice FROM cendekia_reconcile;
