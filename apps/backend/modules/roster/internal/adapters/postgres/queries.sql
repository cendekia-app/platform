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

-- LockGradeLevels serialises every grade-level write of one unit until the transaction ends, so seeding, name and
-- in-use checks read what the previous writer committed.
-- name: LockGradeLevels :exec
SELECT pg_advisory_xact_lock(hashtextextended(@lock_key::text, 0));

-- name: GradeLevels :many
SELECT id, code, name, position, (archived_at IS NOT NULL)::boolean AS archived, version
FROM grade_level
WHERE unit_id = @unit_id AND (@include_archived::boolean OR archived_at IS NULL)
ORDER BY position, id;

-- name: InsertGradeLevel :exec
INSERT INTO grade_level (id, code, name, position, version) VALUES (@id, @code, @name, @position, @version);

-- name: UpdateGradeLevel :execrows
UPDATE grade_level
SET name = @name, position = @position, version = @version, updated_at = now(),
    archived_at = CASE WHEN @archived::boolean THEN coalesce(archived_at, now()) END
WHERE id = @id AND version = @previous;

-- GradeLevelInUse is FR-007's archive check: a class group that is not archived, of a planned or active year.
-- name: GradeLevelInUse :one
SELECT EXISTS (
    SELECT 1 FROM class_group c
    JOIN school_year y ON y.unit_id = c.unit_id AND y.id = c.school_year_id
    WHERE c.unit_id = @unit_id AND c.grade_level_id = @grade_level_id AND c.archived_at IS NULL
        AND y.status IN ('planned', 'active')
);

-- name: Groups :many
SELECT c.* FROM class_group c
JOIN grade_level g ON (g.unit_id,g.id)=(c.unit_id,c.grade_level_id)
WHERE c.unit_id = @unit_id
ORDER BY g.position,c.name_key,c.id;

-- name: Assignments :many
SELECT * FROM homeroom_assignment WHERE unit_id = @unit_id
ORDER BY effective_from,created_at,id DESC;

-- name: InsertGroup :exec
INSERT INTO class_group (id,school_year_id,grade_level_id,name,capacity)
VALUES (@id,@school_year_id,@grade_level_id,@name,sqlc.narg(capacity));

-- name: ChangeGroup :execrows
UPDATE class_group SET grade_level_id = @grade_level_id,name = @name,capacity=sqlc.narg(capacity),
archived_at=CASE WHEN @archived::boolean THEN coalesce(archived_at,now()) ELSE NULL END,
version=version+1,updated_at=now()
WHERE id = @id AND version = @previous;

-- name: AppendAssignment :one
INSERT INTO homeroom_assignment (id,class_group_id,staff_id,effective_from,reason,recorded_by,created_at)
VALUES (@id,@class_group_id,sqlc.narg(staff_id),@effective_from,@reason,@recorded_by,clock_timestamp())
RETURNING created_at;

-- LockSchoolEvents serialises the unit's calendar writes, so a repeated request waits for the first one's key.
-- name: LockSchoolEvents :exec
SELECT pg_advisory_xact_lock(hashtextextended(@lock_key::text, 0));

-- SchoolEvents reads the calendar entries that touch the asked days (FR-075).
-- name: SchoolEvents :many
SELECT id, title, kind, starts_on, ends_on, note, version
FROM school_event
WHERE unit_id = @unit_id AND removed_at IS NULL AND starts_on <= @until AND ends_on >= @since
ORDER BY starts_on, id;

-- name: SchoolEvent :one
SELECT id, title, kind, starts_on, ends_on, note, (removed_at IS NOT NULL)::boolean AS removed, version
FROM school_event
WHERE unit_id = @unit_id AND id = @id
FOR UPDATE;

-- name: InsertSchoolEvent :exec
INSERT INTO school_event (id, title, kind, starts_on, ends_on, note, version)
VALUES (@id, @title, @kind, @starts_on, @ends_on, @note, @version);

-- name: UpdateSchoolEvent :execrows
UPDATE school_event
SET title = @title, kind = @kind, starts_on = @starts_on, ends_on = @ends_on, note = @note, version = @version,
    updated_at = now(), removed_at = CASE WHEN @removed::boolean THEN now() END
WHERE id = @id AND version = @previous;
