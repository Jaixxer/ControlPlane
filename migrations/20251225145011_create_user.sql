-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,

    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,

    -- GitHub linkage
    github_id TEXT UNIQUE,                -- GitHub user ID (string ALWAYS)
    github_login TEXT,
    installation_id TEXT,                 -- GitHub App installation

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_created_at ON users(created_at DESC);
CREATE INDEX idx_users_github_id ON users(github_id) WHERE github_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS users;
