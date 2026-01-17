-- Rollback: 000005_create_experiences_table

DROP TRIGGER IF EXISTS set_experiences_updated_at ON experiences;
DROP TABLE IF EXISTS experiences;
