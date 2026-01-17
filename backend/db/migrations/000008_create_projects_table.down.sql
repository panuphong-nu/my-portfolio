-- Rollback: 000008_create_projects_table

DROP TRIGGER IF EXISTS set_projects_updated_at ON projects;
DROP TABLE IF EXISTS projects;
