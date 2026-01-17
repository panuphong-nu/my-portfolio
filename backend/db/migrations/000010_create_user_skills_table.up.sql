-- Migration: 000010_create_user_skills_table
-- Description: Create user_skills table for skill proficiency per user (optional enhancement)
-- Database: db_portfolio

CREATE TABLE user_skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Foreign keys
    user_id UUID NOT NULL,
    skill_id UUID NOT NULL,
    
    -- Proficiency level (1-5 scale)
    proficiency_level SMALLINT NOT NULL DEFAULT 3,
    
    -- Years of experience with this skill
    years_of_experience DECIMAL(4,1),
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Foreign key constraints
    CONSTRAINT fk_user_skills_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,
    
    CONSTRAINT fk_user_skills_skill
        FOREIGN KEY (skill_id)
        REFERENCES skills(id)
        ON DELETE CASCADE,
    
    -- Prevent duplicate associations
    CONSTRAINT user_skills_unique UNIQUE (user_id, skill_id),
    
    -- Proficiency level validation (1-5)
    CONSTRAINT user_skills_proficiency_range 
        CHECK (proficiency_level >= 1 AND proficiency_level <= 5),
    
    -- Years of experience validation
    CONSTRAINT user_skills_years_range 
        CHECK (years_of_experience IS NULL OR years_of_experience >= 0)
);

-- Index for querying skills by user
CREATE INDEX idx_user_skills_user_id ON user_skills (user_id);

-- Index for querying users by skill
CREATE INDEX idx_user_skills_skill_id ON user_skills (skill_id);

-- Index for proficiency filtering
CREATE INDEX idx_user_skills_proficiency ON user_skills (user_id, proficiency_level DESC);

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_user_skills_updated_at
    BEFORE UPDATE ON user_skills
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE user_skills IS 'Junction table: user skill proficiency levels (1-5 scale)';
COMMENT ON COLUMN user_skills.proficiency_level IS '1=Beginner, 2=Elementary, 3=Intermediate, 4=Advanced, 5=Expert';
