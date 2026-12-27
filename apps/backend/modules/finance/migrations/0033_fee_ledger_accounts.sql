-- +goose Up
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
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check2,
    ADD CONSTRAINT ledger_account_check2 CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'staff_receivable', 'fee_bank', 'fee_cash', 'student_fee_receivable', 'contribution_bank', 'contribution_cash') THEN 'debit' ELSE 'credit' END);
ALTER TABLE ledger_account ADD CONSTRAINT ledger_opening_negative CHECK (allow_negative = (kind = 'opening_balance'));

-- +goose Down
ALTER TABLE ledger_account DROP CONSTRAINT ledger_opening_negative;
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check,
    ADD CONSTRAINT ledger_account_check CHECK ((kind, holder_kind) IN (('student_savings', 'student'), ('custody_cash', 'staff'), ('custody_cash', 'safe'),
        ('bank', 'bank_account'), ('suspense', 'unit'), ('deposit_clearing', 'unit'), ('staff_receivable', 'staff'), ('payable_recipient', 'recipient')));
ALTER TABLE ledger_account DROP CONSTRAINT ledger_account_check2,
    ADD CONSTRAINT ledger_account_check2 CHECK (normal_side = CASE WHEN kind IN ('custody_cash', 'bank', 'staff_receivable') THEN 'debit' ELSE 'credit' END);
