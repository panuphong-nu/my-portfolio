-- Rollback: 000010_create_user_skills_table

DROP TRIGGER IF EXISTS set_user_skills_updated_at ON user_skills;
DROP TABLE IF EXISTS user_skills;
