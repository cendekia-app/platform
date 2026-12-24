-- +goose Up
-- What the operator saw to verify a guardian's authority (0007/FR-072): the kind of document and the day, never its
-- number, a copy or a detail of the child. Evidence registered by another system keeps both columns empty.
ALTER TABLE guardian_evidence
    ADD COLUMN document text CHECK (document IN ('birth_certificate','family_card','court_order')),
    ADD COLUMN seen_on date,
    ADD CONSTRAINT guardian_evidence_seen_check CHECK (num_nonnulls(document, seen_on) IN (0, 2));

-- +goose Down
ALTER TABLE guardian_evidence DROP CONSTRAINT guardian_evidence_seen_check, DROP COLUMN seen_on, DROP COLUMN document;
