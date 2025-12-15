-- ============================================
-- Database Initialization Script
-- ============================================
-- This script runs when PostgreSQL container starts
-- Creates the database and sets up extensions

-- Create the ecommerce database if it doesn't exist
SELECT 'CREATE DATABASE ecommerce'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'ecommerce')\gexec

-- Connect to ecommerce database
\c ecommerce;

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE ecommerce TO postgres;

-- Display success message
DO $$
BEGIN
    RAISE NOTICE 'Database initialization completed successfully!';
END $$;

