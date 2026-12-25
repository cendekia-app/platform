-- Every query runs in a transaction scoped by db.ScopeTx: row-level security limits rows to the scope's units, and
-- unit_id is filled from the scope by the column default. Reads also filter on the scope's unit, so a scope that may
-- read several units still sees only its own students. Only the dedicated reveal and equality queries read sealed NIK material.

-- LockStudents serialises every student write of one unit until the transaction ends, so the possible-duplicate
-- check and NIS numbering read what the previous writer committed.
-- name: LockStudents :exec
SELECT pg_advisory_xact_lock(hashtextextended(@lock_key::text, 0));

-- name: Student :one
SELECT id, full_name, name_key, gender, birth_date, birth_place, nis, nisn, nik_last_four, address,
    admission_kind, origin_school_name, origin_npsn, status, status_since, version, created_at, source_unit_id
FROM student
WHERE unit_id = @unit_id AND id = @id;

-- SearchStudents matches a name key substring, or an NIS or NISN prefix when digits is set, ordered by name key and
-- id from after the cursor.
-- name: StudentNIKDigest :one
SELECT nik_digest FROM student WHERE unit_id = @unit_id AND id = @id;

-- name: SearchStudents :many
SELECT id, full_name, name_key, gender, birth_date, birth_place, nis, nisn, nik_last_four, address,
    admission_kind, origin_school_name, origin_npsn, status, status_since, version, created_at, source_unit_id
FROM student
WHERE unit_id = @unit_id AND (@filter_status::text = '' OR status = @filter_status)
    AND (CASE WHEN @digits::boolean
        THEN starts_with(nis, @q::text) OR starts_with(nisn, @q::text)
        ELSE strpos(name_key, @q::text) > 0 END)
    AND (NOT @has_cursor::boolean OR (name_key, id) > (@after_key::text, @after_id::uuid))
ORDER BY name_key, id
LIMIT @page_size;

-- name: DuplicateCandidates :many
SELECT id FROM student
WHERE unit_id = @unit_id AND name_key = @name_key AND birth_date = @birth_date
ORDER BY id
LIMIT 5;

-- name: InsertStudent :exec
INSERT INTO student (id, foundation_id, full_name, name_key, gender, birth_date, birth_place, nis, nisn,
    nik_ciphertext, nik_key_version, nik_digest, nik_last_four, address, admission_kind, origin_school_name,
    origin_npsn, status, status_since, version, created_at)
VALUES (@id, @foundation_id, @full_name, @name_key, @gender, @birth_date, @birth_place, @nis, @nisn,
    @nik_ciphertext, @nik_key_version, @nik_digest, @nik_last_four, @address, @admission_kind, @origin_school_name,
    @origin_npsn, @status, @status_since, @version, @created_at);

-- name: UpdateStudent :execrows
UPDATE student
SET full_name = @full_name, name_key = @name_key, gender = @gender, birth_date = @birth_date,
    birth_place = @birth_place, nis = @nis, nisn = @nisn, address = @address, origin_school_name = @origin_school_name,
    origin_npsn = @origin_npsn, status = @status, status_since = @status_since, version = @version, updated_at = now()
WHERE unit_id = @unit_id AND id = @id AND version = @previous;

-- name: SetStudentNIK :exec
UPDATE student
SET nik_ciphertext = @nik_ciphertext, nik_key_version = @nik_key_version, nik_digest = @nik_digest,
    nik_last_four = @nik_last_four
WHERE unit_id = @unit_id AND id = @id;

-- name: InsertStatusEntry :exec
INSERT INTO student_status_entry (id, student_id, event, from_status, to_status, effective_on, withdrawal_reason,
    recorded_by, note)
VALUES (@id, @student_id, @event, @from_status, @to_status, @effective_on, @withdrawal_reason, @recorded_by, @note);

-- Idempotency keys last 7 days (spec 0002): an older key reads as new and its row is replaced, whether or not the
-- cleanup job has run yet.

-- name: FindKey :one
SELECT request_hash, response FROM idempotency
WHERE key = @key AND created_at > now() - interval '7 days';

-- name: SaveKey :execrows
INSERT INTO idempotency (key, request_hash, status_code, response) VALUES (@key, @request_hash, @status_code, @response)
ON CONFLICT (unit_id, key) DO UPDATE
SET request_hash = excluded.request_hash, status_code = excluded.status_code,
    response = excluded.response, created_at = now()
WHERE idempotency.created_at <= now() - interval '7 days';

-- name: StudentDirectory :many
SELECT id, unit_id, foundation_id, full_name, nis, nisn, status, status_since, birth_date, birth_place, gender
FROM student WHERE unit_id = @unit_id AND id = ANY(@ids::uuid[])
ORDER BY array_position(@ids::uuid[], id);

-- name: StatusHistory :many
SELECT * FROM student_status_entry
WHERE unit_id = @unit_id AND student_id = @student_id
ORDER BY effective_on DESC, created_at DESC, id;

-- name: RevealNIK :one
SELECT nik_ciphertext, nik_key_version FROM student
WHERE unit_id = @unit_id AND id = @id;

-- name: RefreshStudentTotal :exec
INSERT INTO active_student_total (foundation_id, active)
SELECT foundation_id, count(*) FILTER (WHERE status = 'active')
FROM student WHERE unit_id = tenancy.current_unit() GROUP BY foundation_id
ON CONFLICT (unit_id) DO UPDATE SET active = excluded.active;

-- name: ActiveTotal :one
SELECT coalesce(sum(active),0)::integer FROM active_student_total WHERE foundation_id = @foundation_id;

-- name: LastCandidate :one
SELECT * FROM identifier_candidate WHERE unit_id = tenancy.current_unit()
AND entity_kind = 'student' AND entity_id = @entity_id AND namespace = @namespace
ORDER BY version DESC LIMIT 1;

-- name: SaveCandidate :exec
INSERT INTO identifier_candidate (id, entity_kind, entity_id, namespace, version, ciphertext, key_version, recorded_by)
VALUES (@id, 'student', @entity_id, @namespace, @version, @ciphertext, @key_version, @recorded_by);

-- name: SaveCheck :exec
INSERT INTO identifier_check (id, candidate_id, issuer_source, outcome, checked_on, verified_by)
VALUES (@id, @candidate_id, @issuer_source, @outcome, @checked_on, @verified_by);

-- A conflict or a fresh candidate changes review status, never the verified value.
-- name: PendingIdentifiers :many
SELECT latest.namespace FROM (
    SELECT DISTINCT ON (namespace) id, unit_id, namespace
    FROM identifier_candidate i
    WHERE i.unit_id = @unit_id AND i.entity_kind = 'student' AND i.entity_id = @entity_id
    ORDER BY namespace, version DESC
) latest
WHERE (SELECT c.outcome FROM identifier_check c
       WHERE c.unit_id = latest.unit_id AND c.candidate_id = latest.id
       ORDER BY c.recorded_at DESC, c.id DESC LIMIT 1) IS DISTINCT FROM 'confirmed';
