-- +goose Up
CREATE TABLE projects (
    id UUID PRIMARY KEY,

    owner_id UUID NOT NULL,      -- ✅ USER REFERENCE

    github_id BIGINT UNIQUE,
    name TEXT NOT NULL,
    repo_url TEXT,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- ✅ USER FOREIGN KEY
    CONSTRAINT projects_owner_fk
        FOREIGN KEY (owner_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

-- ✅ Fast per-user project lookups
CREATE INDEX idx_projects_owner_id ON projects(owner_id);

-- ✅ Sorting / pagination
CREATE INDEX idx_projects_created_at ON projects(created_at DESC);

-- ✅ GitHub sync lookups
CREATE INDEX idx_projects_github_id ON projects(github_id);

-- +goose Down
DROP TABLE IF EXISTS projects;
