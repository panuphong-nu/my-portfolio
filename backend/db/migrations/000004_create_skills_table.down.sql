-- Rollback: 000004_create_skills_table

DROP TRIGGER IF EXISTS set_skills_updated_at ON skills;
DROP TABLE IF EXISTS skills;
