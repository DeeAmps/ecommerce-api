-- ============================================
-- Migration: Create Users Table
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- This migration creates the foundational users table
-- for our e-commerce application.

-- Enable UUID extension for generating unique identifiers
-- UUIDs are better than sequential IDs for:
-- 1. Security (can't enumerate users)
-- 2. Distributed systems (no conflicts)
-- 3. Client-side generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create enum for user roles
-- Using ENUM ensures only valid roles can be stored
CREATE TYPE user_role AS ENUM ('customer', 'admin', 'super_admin');

-- Create the users table
CREATE TABLE users (
    -- Primary key using UUID v4
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Email must be unique and is required
    -- VARCHAR(255) is standard for emails
    email VARCHAR(255) NOT NULL,
    
    -- Password hash (bcrypt produces 60 char hashes)
    -- We store the hash, NEVER the plain password
    password_hash VARCHAR(255) NOT NULL,
    
    -- User's name
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    
    -- Optional phone number
    phone VARCHAR(20),
    
    -- Role for authorization
    role user_role NOT NULL DEFAULT 'customer',
    
    -- Email verification status
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    email_verification_token VARCHAR(255),
    email_verification_sent_at TIMESTAMP WITH TIME ZONE,
    
    -- Password reset
    password_reset_token VARCHAR(255),
    password_reset_expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Account status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Login tracking
    last_login_at TIMESTAMP WITH TIME ZONE,
    login_attempts INTEGER NOT NULL DEFAULT 0,
    locked_until TIMESTAMP WITH TIME ZONE,
    
    -- Timestamps (always use TIMESTAMP WITH TIME ZONE)
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Unique constraint on email
    CONSTRAINT users_email_unique UNIQUE (email)
);

-- ============================================
-- Indexes
-- ============================================
-- Indexes speed up queries but slow down writes
-- Only create indexes for columns used in WHERE, JOIN, ORDER BY

-- Email lookup (for login)
CREATE INDEX idx_users_email ON users(email);

-- Role-based queries (for admin panels)
CREATE INDEX idx_users_role ON users(role);

-- Active users filter
CREATE INDEX idx_users_is_active ON users(is_active);

-- Created at for sorting new users
CREATE INDEX idx_users_created_at ON users(created_at DESC);

-- Token lookups (for email verification and password reset)
CREATE INDEX idx_users_email_verification_token ON users(email_verification_token) WHERE email_verification_token IS NOT NULL;
CREATE INDEX idx_users_password_reset_token ON users(password_reset_token) WHERE password_reset_token IS NOT NULL;

-- ============================================
-- Trigger for updated_at
-- ============================================
-- This function automatically updates the updated_at column
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger on users table
CREATE TRIGGER set_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- ============================================
-- Comments for documentation
-- ============================================
COMMENT ON TABLE users IS 'User accounts for customers and administrators';
COMMENT ON COLUMN users.password_hash IS 'Bcrypt hashed password - never store plain text';
COMMENT ON COLUMN users.email_verified IS 'True if user has verified their email address';
COMMENT ON COLUMN users.login_attempts IS 'Failed login attempt counter for rate limiting';
COMMENT ON COLUMN users.locked_until IS 'Account locked until this time due to failed logins';

