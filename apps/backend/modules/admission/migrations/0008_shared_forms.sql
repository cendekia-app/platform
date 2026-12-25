-- +goose Up
-- The form a foundation shares (0059/FR-008). The office points at a wave of one of its schools. That wave has opened, so its form does
-- not change any more and nothing is copied.
CREATE TABLE shared_form (
    unit_id      uuid NOT NULL DEFAULT tenancy.current_unit(),
    school_id    uuid NOT NULL,
    intake_id    uuid NOT NULL,
    shared_by    uuid NOT NULL,
    shared_staff uuid NOT NULL,
    shared_at    timestamptz NOT NULL,
    PRIMARY KEY (unit_id, intake_id)
);

-- Free seats that went from one track of a wave to another (FR-022). Nobody changes a row.
CREATE TABLE seat_move (
    id             uuid PRIMARY KEY,
    unit_id        uuid NOT NULL DEFAULT tenancy.current_unit(),
    from_intake_id uuid NOT NULL,
    to_intake_id   uuid NOT NULL CHECK (to_intake_id <> from_intake_id),
    seats          integer NOT NULL CHECK (seats BETWEEN 1 AND 2000),
    reason         text NOT NULL CHECK (length(reason) BETWEEN 1 AND 200),
    moved_by       uuid NOT NULL,
    moved_staff    uuid NOT NULL,
    moved_at       timestamptz NOT NULL,
    UNIQUE (unit_id, id),
    FOREIGN KEY (unit_id, from_intake_id) REFERENCES intake (unit_id, id),
    FOREIGN KEY (unit_id, to_intake_id) REFERENCES intake (unit_id, id)
);
CREATE INDEX seat_move_from ON seat_move (unit_id, from_intake_id);
CREATE INDEX seat_move_to ON seat_move (unit_id, to_intake_id);

-- +goose StatementBegin
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['shared_form', 'seat_move'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY %I ON %I TO cendekia_app USING (unit_id = (SELECT tenancy.current_unit())
            OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
            WITH CHECK (unit_id = (SELECT tenancy.current_unit()))', t || '_tenant', t);
    END LOOP;
END
$$;
-- +goose StatementEnd
GRANT SELECT, INSERT, DELETE ON shared_form TO cendekia_app;
GRANT SELECT, INSERT ON seat_move TO cendekia_app;

-- +goose Down
DROP TABLE seat_move, shared_form;
