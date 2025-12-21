-- +goose Up
ALTER TABLE users
ADD COLUMN github_id BIGINT UNIQUE,
ADD COLUMN github_login TEXT,
ADD COLUMN github_access_token TEXT;

-- Index for GitHub ID lookups
CREATE INDEX idx_users_github_id ON users(github_id) WHERE github_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_users_github_id;

ALTER TABLE users
DROP COLUMN IF EXISTS github_access_token,
DROP COLUMN IF EXISTS github_login,
DROP COLUMN IF EXISTS github_id;
