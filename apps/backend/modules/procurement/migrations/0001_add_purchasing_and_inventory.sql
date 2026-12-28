-- +goose Up
CREATE TABLE goods_revision (
    target_id uuid NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    kind text NOT NULL CHECK (kind IN ('rules','purchase','goods')),
    action text NOT NULL,
    account_id uuid NOT NULL,
    staff_id uuid NOT NULL,
    request_key text NOT NULL,
    digest bytea NOT NULL,
    requester_id uuid,
    estimate bigint CHECK (estimate > 0),
    awarded bigint CHECK (awarded > 0 AND awarded <= estimate),
    charged bigint CHECK (charged > 0 AND charged = awarded),
    foundation_above bigint CHECK (foundation_above > 0),
    compare_above bigint CHECK (compare_above > 0),
    code text,
    evidence text,
    purchase_id uuid,
    line integer,
    allocated integer CHECK (allocated > 0),
    snapshot jsonb NOT NULL,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (unit_id, target_id, version),
    UNIQUE (unit_id, request_key),
    CHECK (kind <> 'purchase' OR (requester_id IS NOT NULL AND estimate IS NOT NULL)),
    CHECK (kind <> 'goods' OR version > 1 OR code IS NOT NULL)
);
CREATE UNIQUE INDEX goods_revision_code ON goods_revision (unit_id, code) WHERE code IS NOT NULL;
CREATE UNIQUE INDEX goods_revision_payment ON goods_revision (unit_id, evidence) WHERE evidence IS NOT NULL;
CREATE UNIQUE INDEX goods_revision_policy ON goods_revision (unit_id, version) WHERE kind = 'rules';
CREATE INDEX goods_revision_page ON goods_revision (unit_id, kind, target_id DESC, version DESC);
CREATE INDEX goods_revision_allocation ON goods_revision (unit_id, purchase_id, line) WHERE purchase_id IS NOT NULL;

ALTER TABLE goods_revision ENABLE ROW LEVEL SECURITY;
ALTER TABLE goods_revision FORCE ROW LEVEL SECURITY;
CREATE POLICY goods_revision_tenant ON goods_revision
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
GRANT USAGE ON SCHEMA procurement TO cendekia_app;
GRANT SELECT, INSERT ON goods_revision TO cendekia_app;

-- +goose Down
DROP TABLE goods_revision;
REVOKE USAGE ON SCHEMA procurement FROM cendekia_app;
