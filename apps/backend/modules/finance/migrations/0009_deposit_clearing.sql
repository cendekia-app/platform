-- +goose Up
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient')));
-- +goose Down
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient')));
