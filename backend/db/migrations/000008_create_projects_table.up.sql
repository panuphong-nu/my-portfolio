-- Migration: 000008_create_projects_table
-- Description: Create projects table for portfolio projects
-- Database: db_portfolio

CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Project details
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    short_description VARCHAR(500),
    description TEXT,
    
    -- URLs
    project_url TEXT,
    repository_url TEXT,
    
    -- Media
    thumbnail_url TEXT,
    images JSONB DEFAULT '[]'::jsonb,
    
    -- Project timeline
    start_date DATE,
    end_date DATE,
    is_ongoing BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Visibility & featuring
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Display order for portfolio
    display_order INTEGER NOT NULL DEFAULT 0,
    
    -- Soft delete support
    deleted_at TIMESTAMPTZ,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT projects_slug_unique UNIQUE (slug),
    CONSTRAINT projects_date_range_check 
        CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date),
    CONSTRAINT projects_ongoing_no_end_date 
        CHECK (NOT (is_ongoing = TRUE AND end_date IS NOT NULL))
);

-- Index for slug lookup (public API)
CREATE INDEX idx_projects_slug ON projects (slug) 
    WHERE deleted_at IS NULL;

-- Index for featured projects
CREATE INDEX idx_projects_featured ON projects (is_featured, display_order) 
    WHERE is_featured = TRUE AND is_published = TRUE AND deleted_at IS NULL;

-- Index for published projects listing
CREATE INDEX idx_projects_published ON projects (is_published, display_order) 
    WHERE is_published = TRUE AND deleted_at IS NULL;

-- Index for display ordering
CREATE INDEX idx_projects_display_order ON projects (display_order) 
    WHERE deleted_at IS NULL;

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_projects_updated_at
    BEFORE UPDATE ON projects
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE projects IS 'Portfolio projects showcase';
COMMENT ON COLUMN projects.slug IS 'URL-friendly unique identifier for public access';
COMMENT ON COLUMN projects.images IS 'JSONB array of image URLs for project gallery';
COMMENT ON COLUMN projects.is_featured IS 'Flag for highlighting project on homepage';
