-- Migration: 000009_create_project_skills_table
-- Description: Create many-to-many relationship between projects and skills
-- Database: db_portfolio

CREATE TABLE project_skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Foreign keys
    project_id UUID NOT NULL,
    skill_id UUID NOT NULL,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Foreign key constraints
    CONSTRAINT fk_project_skills_project
        FOREIGN KEY (project_id)
        REFERENCES projects(id)
        ON DELETE CASCADE,
    
    CONSTRAINT fk_project_skills_skill
        FOREIGN KEY (skill_id)
        REFERENCES skills(id)
        ON DELETE CASCADE,
    
    -- Prevent duplicate associations
    CONSTRAINT project_skills_unique UNIQUE (project_id, skill_id)
);

-- Index for querying skills by project
CREATE INDEX idx_project_skills_project_id ON project_skills (project_id);

-- Index for querying projects by skill
CREATE INDEX idx_project_skills_skill_id ON project_skills (skill_id);

COMMENT ON TABLE project_skills IS 'Junction table: many-to-many relationship between projects and skills';
