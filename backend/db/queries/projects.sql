-- name: CreateProject :one
INSERT INTO projects (name, slug, short_description, description, project_url, repository_url, thumbnail_url, images, start_date, end_date, is_ongoing, is_featured, is_published, display_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetProjectByID :one
SELECT * FROM projects
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetProjectBySlug :one
SELECT * FROM projects
WHERE slug = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetPublishedProjectBySlug :one
SELECT * FROM projects
WHERE slug = $1 AND is_published = TRUE AND deleted_at IS NULL
LIMIT 1;

-- name: ListProjects :many
SELECT * FROM projects
WHERE deleted_at IS NULL
ORDER BY display_order ASC, created_at DESC;

-- name: ListPublishedProjects :many
SELECT * FROM projects
WHERE is_published = TRUE AND deleted_at IS NULL
ORDER BY display_order ASC, created_at DESC;

-- name: ListFeaturedProjects :many
SELECT * FROM projects
WHERE is_featured = TRUE AND is_published = TRUE AND deleted_at IS NULL
ORDER BY display_order ASC
LIMIT $1;

-- name: UpdateProject :one
UPDATE projects
SET name = $2, slug = $3, short_description = $4, description = $5,
    project_url = $6, repository_url = $7, thumbnail_url = $8, images = $9,
    start_date = $10, end_date = $11, is_ongoing = $12, is_featured = $13,
    is_published = $14, display_order = $15
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: PublishProject :one
UPDATE projects
SET is_published = TRUE
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UnpublishProject :one
UPDATE projects
SET is_published = FALSE
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProject :exec
UPDATE projects
SET deleted_at = NOW()
WHERE id = $1;

-- name: AddSkillToProject :one
INSERT INTO project_skills (project_id, skill_id)
VALUES ($1, $2)
ON CONFLICT (project_id, skill_id) DO NOTHING
RETURNING *;

-- name: RemoveSkillFromProject :exec
DELETE FROM project_skills
WHERE project_id = $1 AND skill_id = $2;

-- name: GetProjectSkills :many
SELECT s.* FROM skills s
JOIN project_skills ps ON s.id = ps.skill_id
WHERE ps.project_id = $1 AND s.deleted_at IS NULL
ORDER BY s.category, s.name;

-- name: GetProjectWithSkills :many
SELECT 
    p.*,
    s.id as skill_id,
    s.name as skill_name,
    s.category as skill_category,
    s.icon_url as skill_icon_url
FROM projects p
LEFT JOIN project_skills ps ON p.id = ps.project_id
LEFT JOIN skills s ON ps.skill_id = s.id AND s.deleted_at IS NULL
WHERE p.slug = $1 AND p.deleted_at IS NULL
ORDER BY s.category, s.name;

-- name: ListPublishedProjectsWithSkills :many
SELECT 
    p.*,
    s.id as skill_id,
    s.name as skill_name,
    s.category as skill_category,
    s.icon_url as skill_icon_url
FROM projects p
LEFT JOIN project_skills ps ON p.id = ps.project_id
LEFT JOIN skills s ON ps.skill_id = s.id AND s.deleted_at IS NULL
WHERE p.is_published = TRUE AND p.deleted_at IS NULL
ORDER BY p.display_order ASC, p.created_at DESC, s.category, s.name;

-- name: ListProjectsBySkill :many
SELECT p.* FROM projects p
JOIN project_skills ps ON p.id = ps.project_id
WHERE ps.skill_id = $1 AND p.is_published = TRUE AND p.deleted_at IS NULL
ORDER BY p.display_order ASC, p.created_at DESC;
