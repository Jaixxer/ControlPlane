-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,

    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- ✅ Fast login lookups
CREATE INDEX idx_users_username ON users(username);

-- ✅ Sorting / pagination
CREATE INDEX idx_users_created_at ON users(created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS users;
