-- +goose Up
-- A guardian reads the savings of one child (0036 FR-011): the balance and what changed it. Memos, recorders, receipts
-- and every other account stay closed.
GRANT USAGE ON SCHEMA finance TO cendekia_family;
GRANT SELECT (id, unit_id, student_id, ledger_account_id, status, opened_on) ON savings_account TO cendekia_family;
GRANT SELECT (id, unit_id, kind, holder_kind, holder_id, balance, status, opened_at, closed_at) ON ledger_account TO cendekia_family;
GRANT SELECT (id, unit_id, journal_id, account_id, amount, posted_on, created_at) ON ledger_posting TO cendekia_family;
GRANT SELECT (id, unit_id, source, source_ref, reversal_of) ON ledger_journal TO cendekia_family;

CREATE POLICY savings_account_family ON savings_account FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND student_id = (SELECT tenancy.family_child()));
CREATE POLICY ledger_account_family ON ledger_account FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND id = (SELECT s.ledger_account_id FROM savings_account s));
CREATE POLICY ledger_posting_family ON ledger_posting FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit()) AND account_id = (SELECT s.ledger_account_id FROM savings_account s));
CREATE POLICY ledger_journal_family ON ledger_journal FOR SELECT TO cendekia_family
    USING (unit_id = (SELECT tenancy.family_unit())
        AND EXISTS (SELECT FROM ledger_posting p WHERE p.unit_id = ledger_journal.unit_id AND p.journal_id = ledger_journal.id));

-- +goose Down
DROP POLICY ledger_journal_family ON ledger_journal;
DROP POLICY ledger_posting_family ON ledger_posting;
DROP POLICY ledger_account_family ON ledger_account;
DROP POLICY savings_account_family ON savings_account;
REVOKE ALL ON savings_account, ledger_account, ledger_posting, ledger_journal FROM cendekia_family;
REVOKE USAGE ON SCHEMA finance FROM cendekia_family;
