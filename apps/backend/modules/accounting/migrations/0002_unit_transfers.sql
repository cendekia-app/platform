-- +goose Up
-- What the office of a foundation asks from a school every month (spec 0054). unit_id is the office, school_id the unit that pays.
-- Either a fixed amount or a share of fees received, in hundredths of a percent. A last month before the first one means that it
-- never applied.
CREATE TABLE contribution (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id  uuid NOT NULL DEFAULT tenancy.current_foundation(),
    school_id      uuid NOT NULL CHECK (school_id <> unit_id),
    name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    amount         bigint CHECK (amount BETWEEN 1 AND 1000000000000),
    share          integer CHECK (share BETWEEN 1 AND 10000),
    first_month    date NOT NULL CHECK (extract(day FROM first_month) = 1),
    last_month     date CHECK (extract(day FROM last_month) = 1),
    submission_key text NOT NULL,
    version        integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK (num_nonnulls(amount, share) = 1),
    UNIQUE (id, unit_id, school_id),
    CONSTRAINT contribution_key UNIQUE (unit_id, submission_key)
);
CREATE INDEX contribution_school ON contribution (school_id);

-- Money from one unit of a foundation to another. unit_id sends, receiver_id receives; each keeps its own entry in its own books.
CREATE TABLE unit_transfer (
    id                uuid PRIMARY KEY,
    unit_id           uuid NOT NULL DEFAULT tenancy.current_unit(),
    foundation_id     uuid NOT NULL DEFAULT tenancy.current_foundation(),
    receiver_id       uuid NOT NULL CHECK (receiver_id <> unit_id),
    day               date NOT NULL,
    amount            bigint NOT NULL CHECK (amount BETWEEN 1 AND 1000000000000),
    memo              text NOT NULL CHECK (length(memo) BETWEEN 1 AND 200),
    proof             text NOT NULL DEFAULT '' CHECK (length(proof) <= 100),
    contribution_id   uuid,
    month             date CHECK (extract(day FROM month) = 1),
    entry_id          uuid NOT NULL,
    state             text NOT NULL DEFAULT 'sent' CHECK (state IN ('sent', 'received', 'refused', 'cancelled')),
    received_on       date CHECK (received_on >= day),
    received_entry_id uuid,
    reason            text NOT NULL DEFAULT '' CHECK (length(reason) <= 500),
    version           integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((contribution_id IS NULL) = (month IS NULL)),
    CHECK ((state = 'received') = (received_entry_id IS NOT NULL) AND (state = 'received') = (received_on IS NOT NULL)),
    CHECK (state <> 'refused' OR reason <> ''),
    UNIQUE (entry_id),
    UNIQUE (received_entry_id),
    FOREIGN KEY (unit_id, entry_id) REFERENCES entry (unit_id, id),
    FOREIGN KEY (receiver_id, received_entry_id) REFERENCES entry (unit_id, id),
    FOREIGN KEY (contribution_id, receiver_id, unit_id) REFERENCES contribution (id, unit_id, school_id)
);
CREATE INDEX unit_transfer_sent ON unit_transfer (unit_id, id DESC);
CREATE INDEX unit_transfer_received ON unit_transfer (receiver_id, id DESC);
CREATE INDEX unit_transfer_contribution ON unit_transfer (contribution_id, month) WHERE contribution_id IS NOT NULL;

ALTER TABLE contribution ENABLE ROW LEVEL SECURITY;
ALTER TABLE contribution FORCE ROW LEVEL SECURITY;
CREATE POLICY contribution_read ON contribution FOR SELECT USING
    (foundation_id = (SELECT tenancy.current_foundation()) AND (SELECT tenancy.current_unit()) IN (unit_id, school_id));
CREATE POLICY contribution_ask ON contribution FOR INSERT WITH CHECK
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));
CREATE POLICY contribution_end ON contribution FOR UPDATE USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()));

ALTER TABLE unit_transfer ENABLE ROW LEVEL SECURITY;
ALTER TABLE unit_transfer FORCE ROW LEVEL SECURITY;
CREATE POLICY transfer_read ON unit_transfer FOR SELECT USING
    (foundation_id = (SELECT tenancy.current_foundation()) AND (SELECT tenancy.current_unit()) IN (unit_id, receiver_id));
CREATE POLICY transfer_send ON unit_transfer FOR INSERT WITH CHECK
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()) AND state = 'sent');
-- The sender may only take back what the receiver does not hold. The receiver answers, and may take the answer back.
CREATE POLICY transfer_cancel ON unit_transfer FOR UPDATE USING
    (unit_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()) AND state IN ('sent', 'refused'))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()) AND state = 'cancelled');
CREATE POLICY transfer_answer ON unit_transfer FOR UPDATE USING
    (receiver_id = (SELECT tenancy.current_unit()) AND foundation_id = (SELECT tenancy.current_foundation()) AND state <> 'cancelled')
    WITH CHECK (receiver_id = (SELECT tenancy.current_unit()) AND state IN ('sent', 'received', 'refused'));

GRANT SELECT, INSERT ON contribution, unit_transfer TO cendekia_app;
GRANT UPDATE (last_month, version) ON contribution TO cendekia_app;
GRANT UPDATE (state, received_on, received_entry_id, reason, version) ON unit_transfer TO cendekia_app;

-- +goose Down
DROP TABLE unit_transfer, contribution;
