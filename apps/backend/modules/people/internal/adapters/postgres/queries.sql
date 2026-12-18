-- Every query runs in a transaction scoped by db.ScopeTx: row-level security limits rows to the scope's units, and
-- unit_id is filled from the scope by the column default. Reads also filter on the scope's unit, so a scope that may
-- read several units still sees only its own students. No query returns the NIK ciphertext or digest.

-- LockStudents serialises every student write of one unit until the transaction ends, so the possible-duplicate
-- check and NIS numbering read what the previous writer committed.
-- name: LockStudents :exec
SELECT pg_advisory_xact_lock(hashtextextended(@lock_key::text, 0));

-- name: Student :one
SELECT id, full_name, name_key, gender, birth_date, birth_place, nis, nisn, nik_last_four, address,
    admission_kind, origin_school_name, origin_npsn, status, status_since, version
FROM student
WHERE unit_id = @unit_id AND id = @id;

-- SearchStudents matches a name key substring, or an NIS or NISN prefix when digits is set, ordered by name key and
-- id from after the cursor.
-- name: StudentNIKDigest :one
SELECT nik_digest FROM student WHERE unit_id = @unit_id AND id = @id;

-- name: SearchStudents :many
SELECT id, full_name, name_key, gender, birth_date, birth_place, nis, nisn, nik_last_four, address,
    admission_kind, origin_school_name, origin_npsn, status, status_since, version
FROM student
WHERE unit_id = @unit_id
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
    origin_npsn, status, status_since, version)
VALUES (@id, @foundation_id, @full_name, @name_key, @gender, @birth_date, @birth_place, @nis, @nisn,
    @nik_ciphertext, @nik_key_version, @nik_digest, @nik_last_four, @address, @admission_kind, @origin_school_name,
    @origin_npsn, @status, @status_since, @version);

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
    recorded_by)
VALUES (@id, @student_id, @event, @from_status, @to_status, @effective_on, @withdrawal_reason, @recorded_by);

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
