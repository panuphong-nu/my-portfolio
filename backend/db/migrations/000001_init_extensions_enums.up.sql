-- Migration: 000001_init_extensions_enums
-- Description: Initialize PostgreSQL extensions and custom enum types
-- Database: db_portfolio

-- Enable UUID generation extension (using pgcrypto for better randomness)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Alternative: uuid-ossp extension (uncomment if preferred)
-- CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Custom ENUM types for controlled vocabulary

-- Skill category enum
CREATE TYPE skill_category AS ENUM (
    'frontend',
    'backend',
    'database',
    'devops',
    'tool',
    'language',
    'soft_skill',
    'other'
);

-- Account status enum for user management
CREATE TYPE account_status AS ENUM (
    'active',
    'inactive',
    'suspended',
    'pending_verification'
);
