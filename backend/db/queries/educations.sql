-- name: CreateEducation :one
INSERT INTO educations (institution, degree, field_of_study, location, start_date, end_date, is_current, grade, description, display_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetEducationByID :one
SELECT * FROM educations
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: ListEducations :many
SELECT * FROM educations
WHERE deleted_at IS NULL
ORDER BY is_current DESC, start_date DESC;

-- name: ListEducationsByDisplayOrder :many
SELECT * FROM educations
WHERE deleted_at IS NULL
ORDER BY display_order ASC, start_date DESC;

-- name: UpdateEducation :one
UPDATE educations
SET institution = $2, degree = $3, field_of_study = $4, location = $5,
    start_date = $6, end_date = $7, is_current = $8, grade = $9, description = $10, display_order = $11
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteEducation :exec
UPDATE educations
SET deleted_at = NOW()
WHERE id = $1;
