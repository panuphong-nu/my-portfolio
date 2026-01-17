-- Migration: 000007_create_educations_table
-- Description: Create educations table for academic history
-- Database: db_portfolio

CREATE TABLE educations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Institution details
    institution VARCHAR(255) NOT NULL,
    degree VARCHAR(255) NOT NULL,
    field_of_study VARCHAR(255) NOT NULL,
    
    -- Location
    location VARCHAR(255),
    
    -- Study period
    start_date DATE NOT NULL,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Grade/GPA (optional)
    grade VARCHAR(50),
    
    -- Description (achievements, activities, etc.)
    description TEXT,
    
    -- Display order for portfolio
    display_order INTEGER NOT NULL DEFAULT 0,
    
    -- Soft delete support
    deleted_at TIMESTAMPTZ,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT educations_date_range_check 
        CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT educations_current_no_end_date 
        CHECK (NOT (is_current = TRUE AND end_date IS NOT NULL))
);

-- Index for date range queries
CREATE INDEX idx_educations_dates ON educations (start_date DESC, end_date DESC) 
    WHERE deleted_at IS NULL;

-- Index for display ordering
CREATE INDEX idx_educations_display_order ON educations (display_order) 
    WHERE deleted_at IS NULL;

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_educations_updated_at
    BEFORE UPDATE ON educations
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE educations IS 'Educational background for portfolio';
COMMENT ON COLUMN educations.is_current IS 'Flag indicating currently enrolled (end_date must be NULL)';
