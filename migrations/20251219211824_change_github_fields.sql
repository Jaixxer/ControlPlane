-- +goose Up
-- Change github_id from BIGINT to TEXT
ALTER TABLE users ALTER COLUMN github_id TYPE TEXT;

-- Rename github_access_token to installation_id
ALTER TABLE users RENAME COLUMN github_access_token TO installation_id;

-- Recreate the index on github_id (since type changed)
DROP INDEX IF EXISTS idx_users_github_id;
CREATE INDEX idx_users_github_id ON users(github_id) WHERE github_id IS NOT NULL;

-- +goose Down
-- Revert: change github_id back to BIGINT
ALTER TABLE users ALTER COLUMN github_id TYPE BIGINT USING github_id::BIGINT;

-- Rename installation_id back to github_access_token
ALTER TABLE users RENAME COLUMN installation_id TO github_access_token;

-- Recreate the index
DROP INDEX IF EXISTS idx_users_github_id;
CREATE INDEX idx_users_github_id ON users(github_id) WHERE github_id IS NOT NULL;
