-- Rollback: 000003_create_user_sessions_table

DROP TRIGGER IF EXISTS set_user_sessions_updated_at ON user_sessions;
DROP TABLE IF EXISTS user_sessions;
