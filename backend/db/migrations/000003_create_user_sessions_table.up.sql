-- Migration: 000003_create_user_sessions_table
-- Description: Create user_sessions table for refresh token management
-- Database: db_portfolio

CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    
    -- Token management
    refresh_token VARCHAR(512) NOT NULL,
    refresh_token_hash VARCHAR(255) NOT NULL,
    
    -- Session metadata
    user_agent TEXT,
    ip_address INET,
    
    -- Expiration
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    
    -- Audit timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Foreign key with cascade delete
    CONSTRAINT fk_user_sessions_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,
    
    -- Unique constraint on refresh token hash
    CONSTRAINT user_sessions_refresh_token_hash_unique UNIQUE (refresh_token_hash)
);

-- Index for user lookup (list user sessions)
CREATE INDEX idx_user_sessions_user_id ON user_sessions (user_id);

-- Index for token validation (by hash)
CREATE INDEX idx_user_sessions_token_hash ON user_sessions (refresh_token_hash) 
    WHERE revoked_at IS NULL;

-- Index for cleanup job (expired sessions)
CREATE INDEX idx_user_sessions_expires_at ON user_sessions (expires_at) 
    WHERE revoked_at IS NULL;

-- Trigger for auto-updating updated_at
CREATE TRIGGER set_user_sessions_updated_at
    BEFORE UPDATE ON user_sessions
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

COMMENT ON TABLE user_sessions IS 'User refresh tokens for JWT authentication flow';
COMMENT ON COLUMN user_sessions.refresh_token_hash IS 'SHA-256 hash of refresh token for secure lookup';
COMMENT ON COLUMN user_sessions.revoked_at IS 'Timestamp when token was revoked (logout or security event)';
