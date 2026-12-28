-- +goose Up
-- Only the non-login function owner can inspect the raw chain across units.
CREATE POLICY verify_entries ON entry FOR SELECT TO cendekia_audit_owner USING (true);
CREATE POLICY verify_heads ON chain_head FOR SELECT TO cendekia_audit_owner USING (true);
-- +goose StatementBegin
CREATE FUNCTION chain_days(first_day date, last_day date)
RETURNS TABLE(unit_id uuid, day date, entry_count bigint, first_seq bigint, last_seq bigint, last_hash bytea)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
 WITH days AS (
    SELECT e.unit_id, (e.occurred_at AT TIME ZONE 'Asia/Jakarta')::date AS day,
           count(*) AS n, min(e.seq) AS lo, max(e.seq) AS hi
    FROM audit.entry e
    WHERE (e.occurred_at AT TIME ZONE 'Asia/Jakarta')::date BETWEEN first_day AND last_day
    GROUP BY 1,2
 )
 SELECT d.unit_id,d.day,d.n,d.lo,d.hi,e.hash FROM days d
 JOIN audit.entry e ON e.unit_id=d.unit_id AND e.seq=d.hi
$$;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE FUNCTION chain_errors()
RETURNS TABLE(unit_id uuid, day date, seq bigint, kind text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
 WITH ordered AS (
    SELECT e.*, lag(e.hash,1,decode(repeat('00',32),'hex')) OVER w AS expected,
           lag(e.seq,1,0) OVER w AS prior
    FROM audit.entry e WINDOW w AS (PARTITION BY e.unit_id ORDER BY e.seq)
 ), checked AS (
    SELECT e.unit_id, (e.occurred_at AT TIME ZONE 'Asia/Jakarta')::date AS day,
      CASE WHEN e.prior+1<>e.seq THEN e.prior+1 ELSE e.seq END AS seq,
      CASE WHEN e.prior+1<>e.seq THEN 'sequence_gap'
           WHEN e.expected<>e.prev_hash OR e.hash<>audit.entry_hash(e.prev_hash,e.unit_id,e.seq,
             e.occurred_at,e.actor_kind,e.actor_subject,e.role,e.source_ip,e.user_agent,e.action,
             e.target_type,e.target_id,e.changes,e.note) THEN 'hash_mismatch' END AS kind
    FROM ordered e
 ), tails AS (
    SELECT DISTINCT ON (unit_id) unit_id,seq,hash,occurred_at FROM audit.entry ORDER BY unit_id,seq DESC
 )
 SELECT * FROM checked WHERE kind IS NOT NULL
 UNION ALL
 SELECT coalesce(h.unit_id,t.unit_id),(coalesce(t.occurred_at,now()) AT TIME ZONE 'Asia/Jakarta')::date,
        coalesce(t.seq,0)+1, CASE WHEN h.last_seq IS DISTINCT FROM t.seq THEN 'sequence_gap' ELSE 'hash_mismatch' END
 FROM audit.chain_head h FULL JOIN tails t USING(unit_id)
 WHERE h.last_seq IS DISTINCT FROM t.seq OR h.last_hash IS DISTINCT FROM t.hash
$$;
-- +goose StatementEnd
-- The new owner needs CREATE on the schema unless the migrating role is a superuser (it is not on Neon).
GRANT CREATE ON SCHEMA audit TO cendekia_audit_owner;
ALTER FUNCTION chain_days(date,date) OWNER TO cendekia_audit_owner;
ALTER FUNCTION chain_errors() OWNER TO cendekia_audit_owner;
REVOKE CREATE ON SCHEMA audit FROM cendekia_audit_owner;
REVOKE ALL ON FUNCTION chain_days(date,date),chain_errors() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION chain_days(date,date),chain_errors() TO cendekia_reconcile;
CREATE UNIQUE INDEX one_open_break ON chain_break(unit_id,day,kind,seq) NULLS NOT DISTINCT WHERE resolved_at IS NULL;
GRANT SELECT,INSERT ON daily_digest,chain_break,verification TO cendekia_reconcile;
CREATE POLICY digest_job ON daily_digest TO cendekia_reconcile USING (true) WITH CHECK (true);
CREATE POLICY break_job ON chain_break TO cendekia_reconcile USING (true) WITH CHECK (true);
CREATE POLICY verification_job ON verification TO cendekia_reconcile USING (true) WITH CHECK (true);
CREATE POLICY break_event ON outbox FOR INSERT TO cendekia_reconcile WITH CHECK (name='audit.chain_broken');
GRANT INSERT ON outbox TO cendekia_reconcile;

-- +goose Down
REVOKE INSERT ON outbox FROM cendekia_reconcile;
DROP POLICY break_event ON outbox;
DROP POLICY verification_job ON verification;
DROP POLICY break_job ON chain_break;
DROP POLICY digest_job ON daily_digest;
REVOKE SELECT,INSERT ON daily_digest,chain_break,verification FROM cendekia_reconcile;
DROP INDEX one_open_break;
DROP FUNCTION chain_days(date,date),chain_errors();
DROP POLICY verify_entries ON entry;
DROP POLICY verify_heads ON chain_head;
