-- +goose Up
CREATE TABLE jobs (
    id UUID PRIMARY KEY,

    project_id UUID NOT NULL,
    owner_id   UUID NOT NULL,

    status TEXT NOT NULL DEFAULT 'QUEUED',
    CONSTRAINT jobs_status_check 
        CHECK (status IN ('QUEUED', 'RUNNING', 'SUCCEEDED', 'FAILED', 'CANCELLED', 'TIMED_OUT')),

    git_ref TEXT NOT NULL,
    commit_hash VARCHAR(40) NOT NULL,
    config_snapshot JSONB NOT NULL,

    worker_id UUID,
    token_version INT NOT NULL DEFAULT 0,

    heartbeat_at TIMESTAMP,
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    exit_code INT,
    log_path TEXT,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT jobs_project_fk
        FOREIGN KEY (project_id)
        REFERENCES projects(id)
        ON DELETE CASCADE,

    CONSTRAINT jobs_owner_fk
        FOREIGN KEY (owner_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_jobs_dequeue 
ON jobs(created_at) 
WHERE status = 'QUEUED';

CREATE INDEX idx_jobs_heartbeat 
ON jobs(heartbeat_at) 
WHERE status = 'RUNNING';

CREATE INDEX idx_jobs_project_id ON jobs(project_id);
CREATE INDEX idx_jobs_owner_id   ON jobs(owner_id);
CREATE INDEX idx_jobs_status     ON jobs(status);

-- +goose Down
DROP TABLE IF EXISTS jobs;
