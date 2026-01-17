-- Rollback: 000001_init_extensions_enums
-- WARNING: Dropping enums will fail if tables using them still exist

DROP TYPE IF EXISTS account_status;
DROP TYPE IF EXISTS skill_category;

-- Note: Extensions are generally not dropped in rollback
-- DROP EXTENSION IF EXISTS "pgcrypto";
