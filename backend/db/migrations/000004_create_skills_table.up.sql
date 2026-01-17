-- Migration: 000004_create_skills_table
-- Description: Create skills master data table
-- Database: db_portfolio

CREATE TABLE skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Skill information
    name VARCHAR(100) NOT NULL,
    category skill_category NOT NULL,
    
    -- Optional metadata
    icon_url TEXT,
    description TEXT,
    
    -- Soft delete support
    deleted_at TIMESTAMPTZ,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Unique constraint on skill name (case-insensitive)
    CONSTRAINT skills_name_unique UNIQUE (name)
);

-- Index for category filtering
CREATE INDEX idx_skills_category ON skills (category) WHERE deleted_at IS NULL;

-- Index for name search (case-insensitive)
CREATE INDEX idx_skills_name_lower ON skills (LOWER(name)) WHERE deleted_at IS NULL;

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_skills_updated_at
    BEFORE UPDATE ON skills
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE skills IS 'Master data table for reusable skills/technologies across experiences and projects';
COMMENT ON COLUMN skills.category IS 'Skill category: frontend, backend, database, devops, tool, language, soft_skill, other';
