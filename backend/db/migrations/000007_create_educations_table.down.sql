-- Rollback: 000007_create_educations_table

DROP TRIGGER IF EXISTS set_educations_updated_at ON educations;
DROP TABLE IF EXISTS educations;
