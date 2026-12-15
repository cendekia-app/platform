-- Every query runs in a transaction scoped by db.ScopeTx: row-level security limits rows to the scope's units, and
-- unit_id is filled from the scope by the column default. Reads also filter on the scope's unit, so a scope that may
-- read several units still sees only its own years.

-- LockSchoolYears serialises every school-year write of one unit until the transaction ends, so the overlap and
-- active-year checks read what the previous writer committed (spec 0007 Data).
-- name: LockSchoolYears :exec
SELECT pg_advisory_xact_lock(hashtextextended(@lock_key::text, 0));

-- name: SchoolYears :many
SELECT y.id, y.name, y.starts_on, y.ends_on, y.status, y.version,
    s.id AS semester_id, s.number, s.starts_on AS semester_starts_on, s.ends_on AS semester_ends_on,
    s.version AS semester_version
FROM school_year y
JOIN semester s ON s.unit_id = y.unit_id AND s.school_year_id = y.id
WHERE y.unit_id = @unit_id
ORDER BY y.starts_on DESC, y.id, s.number;

-- name: InsertSchoolYear :exec
INSERT INTO school_year (id, name, starts_on, ends_on, status, version)
VALUES (@id, @name, @starts_on, @ends_on, @status, @version);

-- name: InsertSemester :exec
INSERT INTO semester (id, school_year_id, number, starts_on, ends_on, version)
VALUES (@id, @school_year_id, @number, @starts_on, @ends_on, @version);

-- name: UpdateSchoolYear :execrows
UPDATE school_year
SET starts_on = @starts_on, ends_on = @ends_on, status = @status, version = @version, updated_at = now()
WHERE id = @id AND version = @previous;

-- name: UpdateSemester :execrows
UPDATE semester
SET starts_on = @starts_on, ends_on = @ends_on, version = @version, updated_at = now()
WHERE id = @id AND version = @previous;

-- Idempotency keys last 7 days (spec 0002): an older key reads as
-- new and its row is replaced, whether or not the cleanup job has run yet.

-- name: FindKey :one
SELECT request_hash, response FROM idempotency
WHERE key = @key AND created_at > now() - interval '7 days';

-- name: SaveKey :execrows
INSERT INTO idempotency (key, request_hash, status_code, response) VALUES (@key, @request_hash, @status_code, @response)
ON CONFLICT (unit_id, key) DO UPDATE
SET request_hash = excluded.request_hash, status_code = excluded.status_code,
    response = excluded.response, created_at = now()
WHERE idempotency.created_at <= now() - interval '7 days';
