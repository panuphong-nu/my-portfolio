-- name: CreateExperience :one
INSERT INTO experiences (company_name, position, location, employment_type, start_date, end_date, is_current, description, display_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetExperienceByID :one
SELECT * FROM experiences
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: ListExperiences :many
SELECT * FROM experiences
WHERE deleted_at IS NULL
ORDER BY is_current DESC, start_date DESC;

-- name: ListExperiencesByDisplayOrder :many
SELECT * FROM experiences
WHERE deleted_at IS NULL
ORDER BY display_order ASC, start_date DESC;

-- name: GetCurrentExperience :one
SELECT * FROM experiences
WHERE is_current = TRUE AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateExperience :one
UPDATE experiences
SET company_name = $2, position = $3, location = $4, employment_type = $5,
    start_date = $6, end_date = $7, is_current = $8, description = $9, display_order = $10
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteExperience :exec
UPDATE experiences
SET deleted_at = NOW()
WHERE id = $1;

-- name: AddSkillToExperience :one
INSERT INTO experience_skills (experience_id, skill_id)
VALUES ($1, $2)
ON CONFLICT (experience_id, skill_id) DO NOTHING
RETURNING *;

-- name: RemoveSkillFromExperience :exec
DELETE FROM experience_skills
WHERE experience_id = $1 AND skill_id = $2;

-- name: GetExperienceSkills :many
SELECT s.* FROM skills s
JOIN experience_skills es ON s.id = es.skill_id
WHERE es.experience_id = $1 AND s.deleted_at IS NULL
ORDER BY s.category, s.name;

-- name: GetExperienceWithSkills :many
SELECT 
    e.*,
    s.id as skill_id,
    s.name as skill_name,
    s.category as skill_category,
    s.icon_url as skill_icon_url
FROM experiences e
LEFT JOIN experience_skills es ON e.id = es.experience_id
LEFT JOIN skills s ON es.skill_id = s.id AND s.deleted_at IS NULL
WHERE e.deleted_at IS NULL
ORDER BY e.is_current DESC, e.start_date DESC, s.category, s.name;
