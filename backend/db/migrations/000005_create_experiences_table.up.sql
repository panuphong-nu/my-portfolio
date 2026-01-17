-- Migration: 000005_create_experiences_table
-- Description: Create experiences table for work history
-- Database: db_portfolio

CREATE TABLE experiences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Experience details
    company_name VARCHAR(255) NOT NULL,
    position VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    
    -- Employment type
    employment_type VARCHAR(50),
    
    -- Period
    start_date DATE NOT NULL,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Description (supports markdown)
    description TEXT,
    
    -- Display order for portfolio
    display_order INTEGER NOT NULL DEFAULT 0,
    
    -- Soft delete support
    deleted_at TIMESTAMPTZ,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT experiences_date_range_check 
        CHECK (end_date IS NULL OR end_date >= start_date),
    CONSTRAINT experiences_current_no_end_date 
        CHECK (NOT (is_current = TRUE AND end_date IS NOT NULL))
);

-- Index for date range queries
CREATE INDEX idx_experiences_dates ON experiences (start_date DESC, end_date DESC) 
    WHERE deleted_at IS NULL;

-- Index for current position lookup
CREATE INDEX idx_experiences_current ON experiences (is_current) 
    WHERE is_current = TRUE AND deleted_at IS NULL;

-- Index for display ordering
CREATE INDEX idx_experiences_display_order ON experiences (display_order) 
    WHERE deleted_at IS NULL;

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_experiences_updated_at
    BEFORE UPDATE ON experiences
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE experiences IS 'Work experience history for portfolio';
COMMENT ON COLUMN experiences.is_current IS 'Flag indicating current employment (end_date must be NULL)';
COMMENT ON COLUMN experiences.display_order IS 'Custom ordering for portfolio display (lower = higher priority)';
