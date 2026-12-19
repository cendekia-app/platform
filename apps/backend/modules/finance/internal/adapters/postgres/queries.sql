-- Every query runs after db.InTenantBatch has set the scope: row-level security limits reads to the scope's unit, and
-- unit_id is filled from it by the column default, so no query passes a unit.

-- name: GetAccount :one
SELECT a.id, a.student_id, COALESCE(l.balance, a.balance)::bigint AS balance, (a.ledger_account_id IS NOT NULL)::boolean AS linked
FROM savings_account a
LEFT JOIN ledger_account l ON (a.unit_id, a.ledger_account_id) = (l.unit_id, l.id)
WHERE a.id = $1;

-- name: EnsureAccounts :one
WITH input AS (
    SELECT unnest(@ids::uuid[]) AS id, unnest(@student_ids::uuid[]) AS student_id
),
ins AS (
    INSERT INTO savings_account (id, student_id)
    SELECT i.id, i.student_id FROM input i
    ON CONFLICT DO NOTHING
    RETURNING id
)
SELECT count(*)::bigint AS created FROM ins;

-- RecordDeposit records a whole collective deposit in one statement: every CTE sees the same snapshot, and nothing is
-- written unless every account is visible to this unit (ok) and the idempotency key is new. A replayed key returns the
-- earlier batch and writes nothing.
-- name: RecordDeposit :one
WITH lines AS (
    -- Set-returning functions in one select list advance together, so the three arrays zip row by row.
    SELECT unnest(@entry_ids::uuid[]) AS entry_id, unnest(@account_ids::uuid[]) AS account_id,
        unnest(@amounts::bigint[]) AS amount
),
valid AS (
    SELECT count(*) = cardinality(@account_ids::uuid[]) AS ok
    FROM savings_account
    WHERE id = ANY (@account_ids::uuid[]) AND ledger_account_id IS NULL
),
prev AS (
    SELECT i.batch_id FROM idempotency i WHERE i.key = @key
),
prev_match AS (
    SELECT
        EXISTS (SELECT 1 FROM prev)
        AND NOT EXISTS (
            SELECT e.account_id, e.amount, COALESCE(e.note, '')
            FROM savings_entry e
            WHERE e.batch_id = (SELECT batch_id FROM prev)
            EXCEPT ALL
            SELECT l.account_id, l.amount, COALESCE(sqlc.narg(note)::text, '')
            FROM lines l
        )
        AND NOT EXISTS (
            SELECT l.account_id, l.amount, COALESCE(sqlc.narg(note)::text, '')
            FROM lines l
            EXCEPT ALL
            SELECT e.account_id, e.amount, COALESCE(e.note, '')
            FROM savings_entry e
            WHERE e.batch_id = (SELECT batch_id FROM prev)
        ) AS body_matches
),
claim AS (
    INSERT INTO idempotency (key, batch_id)
    SELECT @key, @batch_id
    WHERE (SELECT ok FROM valid) AND NOT EXISTS (SELECT 1 FROM prev)
    ON CONFLICT (unit_id, key) DO NOTHING
    RETURNING batch_id
),
balances AS (
    UPDATE savings_account a
    SET balance = a.balance + l.amount
    FROM lines l
    WHERE a.id = l.account_id AND EXISTS (SELECT 1 FROM claim)
    RETURNING a.id
),
entries AS (
    INSERT INTO savings_entry (id, account_id, batch_id, kind, amount, note)
    SELECT l.entry_id, l.account_id, @batch_id, 'deposit', l.amount, sqlc.narg(note)
    FROM lines l
    WHERE EXISTS (SELECT 1 FROM claim)
    RETURNING id
),
event AS (
    INSERT INTO outbox (id, name, occurred_at, payload)
    SELECT @event_id, @event_name, @occurred_at, @payload
    WHERE EXISTS (SELECT 1 FROM claim)
    RETURNING id
)
SELECT
    (SELECT ok FROM valid)::bool AS ok,
    COALESCE((SELECT batch_id FROM claim), (SELECT batch_id FROM prev))::uuid AS batch_id,
    (SELECT count(*) FROM prev) > 0 AS replayed,
    (SELECT body_matches FROM prev_match)::bool AS body_matches,
    (SELECT count(*) FROM balances) AS updated,
    (SELECT count(*) FROM entries) AS written,
    (SELECT count(*) FROM event) AS events;
