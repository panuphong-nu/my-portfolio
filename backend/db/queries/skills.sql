-- name: CreateSkill :one
INSERT INTO skills (name, category, icon_url, description)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSkillByID :one
SELECT * FROM skills
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetSkillByName :one
SELECT * FROM skills
WHERE LOWER(name) = LOWER($1) AND deleted_at IS NULL
LIMIT 1;

-- name: ListSkills :many
SELECT * FROM skills
WHERE deleted_at IS NULL
ORDER BY category, name;

-- name: ListSkillsByCategory :many
SELECT * FROM skills
WHERE category = $1 AND deleted_at IS NULL
ORDER BY name;

-- name: UpdateSkill :one
UPDATE skills
SET name = $2, category = $3, icon_url = $4, description = $5
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteSkill :exec
UPDATE skills
SET deleted_at = NOW()
WHERE id = $1;

-- name: SearchSkills :many
SELECT * FROM skills
WHERE LOWER(name) LIKE LOWER($1) AND deleted_at IS NULL
ORDER BY name
LIMIT $2;
