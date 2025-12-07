-- =========================

-- name: CreateJob :one
INSERT INTO jobs (
    id, project_id, owner_id,
    status, git_ref, commit_hash, config_snapshot,
    created_at, updated_at
) VALUES (
    $1, $2, $3,
    'QUEUED', $4, $5, $6,
    NOW(), NOW()
)
RETURNING *;


-- name: GetJob :one
SELECT *
FROM jobs 
WHERE id = $1
LIMIT 1;


-- name: GetJobsByProjectID :many
SELECT *
FROM jobs 
WHERE project_id = $1 
ORDER BY created_at DESC;


-- name: GetJobsByOwnerID :many
SELECT *
FROM jobs 
WHERE owner_id = $1
ORDER BY created_at DESC;


-- name: ListJobs :many
SELECT *
FROM jobs 
ORDER BY created_at DESC 
LIMIT $1 OFFSET $2;


-- name: ListPendingJobs :many
SELECT *
FROM jobs 
WHERE status = 'QUEUED' 
ORDER BY created_at ASC 
LIMIT $1;


-- name: ListRunningJobs :many
SELECT *
FROM jobs 
WHERE status = 'RUNNING' 
ORDER BY started_at ASC;


-- name: ListJobsByStatus :many
SELECT *
FROM jobs 
WHERE status = $1 
ORDER BY created_at DESC 
LIMIT $2 OFFSET $3;


-- name: UpdateJobStatus :one
UPDATE jobs 
SET status = $2, updated_at = NOW() 
WHERE id = $1
  AND status NOT IN ('COMPLETED', 'FAILED', 'TIMED_OUT', 'CANCELLED')
RETURNING *;


-- name: ClaimJob :one
UPDATE jobs 
SET status = 'RUNNING', 
    worker_id = $2, 
    token_version = token_version + 1,
    started_at = NOW(),
    heartbeat_at = NOW(),
    updated_at = NOW()
WHERE id = $1 
  AND status = 'QUEUED'
RETURNING *;


-- name: UpdateJobHeartbeat :exec
UPDATE jobs 
SET heartbeat_at = NOW(), updated_at = NOW() 
WHERE id = $1 
  AND worker_id = $2 
  AND token_version = $3;


-- name: CompleteJob :one
UPDATE jobs 
SET status = $2, 
    finished_at = NOW(), 
    exit_code = $3, 
    log_path = $4,
    updated_at = NOW() 
WHERE id = $1 
  AND status = 'RUNNING'
RETURNING *;


-- name: CancelJob :one
UPDATE jobs 
SET status = 'CANCELLED', 
    finished_at = NOW(),
    updated_at = NOW() 
WHERE id = $1 
  AND status IN ('QUEUED', 'RUNNING')
RETURNING *;


-- name: TimeoutStaleJobs :many
UPDATE jobs 
SET status = 'TIMED_OUT', 
    finished_at = NOW(),
    updated_at = NOW() 
WHERE status = 'RUNNING' 
  AND heartbeat_at < NOW() - INTERVAL '5 minutes'
RETURNING *;


-- name: DeleteJob :exec
DELETE FROM jobs 
WHERE id = $1;


-- name: DeleteJobsByProjectID :exec
DELETE FROM jobs 
WHERE project_id = $1;


-- name: CountJobsByStatus :one
SELECT COUNT(*)
FROM jobs 
WHERE status = $1;


-- name: CountJobsByProjectID :one
SELECT COUNT(*)
FROM jobs 
WHERE project_id = $1;
