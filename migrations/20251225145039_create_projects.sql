-- +goose Up
CREATE TABLE projects (
    id UUID PRIMARY KEY,

    owner_id UUID NOT NULL,

    github_id BIGINT NOT NULL,          -- GitHub Repo internal ID
    name TEXT NOT NULL,
    repo_url TEXT,

    -- MVP tracking
    current_branch TEXT NOT NULL DEFAULT 'main',
    latest_built_commit CHAR(40),

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT projects_owner_fk
        FOREIGN KEY (owner_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    -- one repo per user
    CONSTRAINT projects_repo_unique_per_user
        UNIQUE (owner_id, github_id)
);

CREATE INDEX idx_projects_owner_id ON projects(owner_id);
CREATE INDEX idx_projects_github_id ON projects(github_id);
CREATE INDEX idx_projects_created_at ON projects(created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS projects;
