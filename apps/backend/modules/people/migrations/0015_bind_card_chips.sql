-- +goose Up
-- Bind a chip to a card, never to a pupil or a payment account. Replacement starts unbound.
CREATE UNIQUE INDEX card_unit_identity ON card (unit_id, id);
CREATE TABLE card_chip (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    card_id uuid NOT NULL,
    chip_digest bytea NOT NULL CHECK (octet_length(chip_digest) = 32),
    submission_key text NOT NULL CHECK (length(submission_key) BETWEEN 1 AND 64),
    linked_at timestamptz NOT NULL,
    UNIQUE (unit_id, card_id),
    UNIQUE (unit_id, chip_digest),
    UNIQUE (unit_id, submission_key),
    FOREIGN KEY (unit_id, card_id) REFERENCES card (unit_id, id)
);
ALTER TABLE card_chip ENABLE ROW LEVEL SECURITY;
ALTER TABLE card_chip FORCE ROW LEVEL SECURITY;
CREATE POLICY card_chip_tenant ON card_chip TO cendekia_app
    USING (unit_id = (SELECT tenancy.current_unit()))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT SELECT, INSERT ON card_chip TO cendekia_app;

-- +goose Down
DROP TABLE card_chip;
DROP INDEX card_unit_identity;
