-- Add Google OAuth fields to existing users table
-- Run this if you already have a users table without Google fields

ALTER TABLE users ADD COLUMN IF NOT EXISTS google_id VARCHAR(255) UNIQUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS google_email VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS name VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS picture TEXT;

-- Create index for Google ID
CREATE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id);

-- Display updated table structure
\d users;
