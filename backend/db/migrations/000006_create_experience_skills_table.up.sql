-- Migration: 000006_create_experience_skills_table
-- Description: Create many-to-many relationship between experiences and skills
-- Database: db_portfolio

CREATE TABLE experience_skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Foreign keys
    experience_id UUID NOT NULL,
    skill_id UUID NOT NULL,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Foreign key constraints
    CONSTRAINT fk_experience_skills_experience
        FOREIGN KEY (experience_id)
        REFERENCES experiences(id)
        ON DELETE CASCADE,
    
    CONSTRAINT fk_experience_skills_skill
        FOREIGN KEY (skill_id)
        REFERENCES skills(id)
        ON DELETE CASCADE,
    
    -- Prevent duplicate associations
    CONSTRAINT experience_skills_unique UNIQUE (experience_id, skill_id)
);

-- Index for querying skills by experience
CREATE INDEX idx_experience_skills_experience_id ON experience_skills (experience_id);

-- Index for querying experiences by skill
CREATE INDEX idx_experience_skills_skill_id ON experience_skills (skill_id);

COMMENT ON TABLE experience_skills IS 'Junction table: many-to-many relationship between experiences and skills';
