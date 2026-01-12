-- Migration: Add Dual Balance System Fields
-- Description: Adds fields for daily free credits, velocity limiting, and daily cap tracking
-- Date: 2026-01-01

-- Add new columns to users table
ALTER TABLE users
ADD COLUMN IF NOT EXISTS daily_credits INTEGER DEFAULT 5,
ADD COLUMN IF NOT EXISTS daily_credits_reset_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
ADD COLUMN IF NOT EXISTS last_action_at TIMESTAMP,
ADD COLUMN IF NOT EXISTS daily_action_count INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS daily_action_reset_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_daily_credits_reset_at ON users(daily_credits_reset_at);
CREATE INDEX IF NOT EXISTS idx_users_daily_action_reset_at ON users(daily_action_reset_at);
CREATE INDEX IF NOT EXISTS idx_users_last_action_at ON users(last_action_at);

-- Update existing users to have 5 daily credits
UPDATE users
SET daily_credits = 5,
    daily_credits_reset_at = CURRENT_TIMESTAMP,
    daily_action_count = 0,
    daily_action_reset_at = CURRENT_TIMESTAMP
WHERE daily_credits IS NULL;

-- Add comment for documentation
COMMENT ON COLUMN users.daily_credits IS 'Current daily free credits (resets every 24h)';
COMMENT ON COLUMN users.daily_credits_reset_at IS 'Timestamp of last daily credits reset';
COMMENT ON COLUMN users.last_action_at IS 'Timestamp of last user action (for velocity limiting)';
COMMENT ON COLUMN users.daily_action_count IS 'Number of actions today (max 100)';
COMMENT ON COLUMN users.daily_action_reset_at IS 'Timestamp of last daily action count reset';
