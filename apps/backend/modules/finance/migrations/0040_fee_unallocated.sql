-- +goose Up
-- A payment on a wrong bill is held for the unit until it is recorded on the right one.
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient'),
        ('student_fee_receivable', 'student'),
        ('fee_income', 'unit'),
        ('fee_bank', 'bank_account'),
        ('fee_cash', 'staff'),
        ('contribution_bank', 'bank_account'),
        ('contribution_cash', 'staff'),
        ('contribution_income', 'unit'),
        ('opening_balance', 'unit'),
        ('fee_unallocated', 'unit'),
        ('fee_cash', 'safe'),
        ('contribution_cash', 'safe')));

-- +goose Down
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient'),
        ('student_fee_receivable', 'student'),
        ('fee_income', 'unit'),
        ('fee_bank', 'bank_account'),
        ('fee_cash', 'staff'),
        ('contribution_bank', 'bank_account'),
        ('contribution_cash', 'staff'),
        ('contribution_income', 'unit'),
        ('opening_balance', 'unit'),
        ('fee_cash', 'safe'),
        ('contribution_cash', 'safe')));
