-- Every query runs inside db.InConsoleBatch with console scope active.

-- name: EnsureFoundation :one
WITH ins AS (
    INSERT INTO foundation (id, name)
    VALUES (@id, @name)
    ON CONFLICT (id) DO NOTHING
    RETURNING id, name, true AS created
)
SELECT id, name, created FROM ins
UNION ALL
SELECT id, name, false AS created FROM foundation WHERE id = @id AND NOT EXISTS (SELECT 1 FROM ins);

-- name: EnsureInstitution :one
WITH ins AS (
    INSERT INTO institution (id, foundation_id, name)
    VALUES (@id, @foundation_id, @name)
    ON CONFLICT (id) DO NOTHING
    RETURNING id, foundation_id, name, true AS created
)
SELECT id, foundation_id, name, created FROM ins
UNION ALL
SELECT id, foundation_id, name, false AS created FROM institution WHERE id = @id AND NOT EXISTS (SELECT 1 FROM ins);

-- name: EnsureUnit :one
WITH ins AS (
    INSERT INTO unit (id, institution_id, name, level, npsn, regency)
    VALUES (@id, @institution_id, @name, @level, sqlc.narg(npsn), sqlc.narg(regency))
    ON CONFLICT (id) DO NOTHING
    RETURNING id, institution_id, name, level, npsn, true AS created
)
SELECT id, institution_id, name, level, npsn, created FROM ins
UNION ALL
SELECT id, institution_id, name, level, npsn, false AS created FROM unit WHERE id = @id AND NOT EXISTS (SELECT 1 FROM ins);
