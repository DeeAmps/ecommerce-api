-- ============================================
-- Rollback: Drop Users Table
-- ============================================
-- This migration reverses the users table creation

-- Drop trigger first
DROP TRIGGER IF EXISTS set_users_updated_at ON users;

-- Drop the users table
DROP TABLE IF EXISTS users;

-- Drop the user_role enum type
DROP TYPE IF EXISTS user_role;

-- Note: We don't drop uuid-ossp extension as other tables might use it
-- Note: We don't drop trigger_set_updated_at function as other tables might use it

