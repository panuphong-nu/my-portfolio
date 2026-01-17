-- name: AddUserSkill :one
INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, skill_id) DO UPDATE
SET proficiency_level = EXCLUDED.proficiency_level, years_of_experience = EXCLUDED.years_of_experience
RETURNING *;

-- name: GetUserSkill :one
SELECT us.*, s.name as skill_name, s.category as skill_category, s.icon_url as skill_icon_url
FROM user_skills us
JOIN skills s ON us.skill_id = s.id
WHERE us.user_id = $1 AND us.skill_id = $2 AND s.deleted_at IS NULL
LIMIT 1;

-- name: ListUserSkills :many
SELECT us.*, s.name as skill_name, s.category as skill_category, s.icon_url as skill_icon_url
FROM user_skills us
JOIN skills s ON us.skill_id = s.id
WHERE us.user_id = $1 AND s.deleted_at IS NULL
ORDER BY s.category, us.proficiency_level DESC, s.name;

-- name: ListUserSkillsByCategory :many
SELECT us.*, s.name as skill_name, s.category as skill_category, s.icon_url as skill_icon_url
FROM user_skills us
JOIN skills s ON us.skill_id = s.id
WHERE us.user_id = $1 AND s.category = $2 AND s.deleted_at IS NULL
ORDER BY us.proficiency_level DESC, s.name;

-- name: ListUserTopSkills :many
SELECT us.*, s.name as skill_name, s.category as skill_category, s.icon_url as skill_icon_url
FROM user_skills us
JOIN skills s ON us.skill_id = s.id
WHERE us.user_id = $1 AND s.deleted_at IS NULL
ORDER BY us.proficiency_level DESC, us.years_of_experience DESC NULLS LAST
LIMIT $2;

-- name: UpdateUserSkillProficiency :one
UPDATE user_skills
SET proficiency_level = $3, years_of_experience = $4
WHERE user_id = $1 AND skill_id = $2
RETURNING *;

-- name: RemoveUserSkill :exec
DELETE FROM user_skills
WHERE user_id = $1 AND skill_id = $2;

-- name: RemoveAllUserSkills :exec
DELETE FROM user_skills
WHERE user_id = $1;
