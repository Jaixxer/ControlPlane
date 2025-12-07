
-- name: CreateProject :one
INSERT INTO projects (
    id, owner_id, github_id, name, repo_url, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, NOW(), NOW()
)
RETURNING *;


-- name: GetProjectByID :one
SELECT *
FROM projects
WHERE id = $1
LIMIT 1;


-- name: GetProjectByGithubID :one
SELECT *
FROM projects
WHERE github_id = $1
LIMIT 1;


-- name: GetProjectsByOwnerID :many
SELECT *
FROM projects
WHERE owner_id = $1
ORDER BY created_at DESC;


-- name: ListProjects :many
SELECT *
FROM projects
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: UpdateProject :one
UPDATE projects
SET name = $2,
    repo_url = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: DeleteProject :exec
DELETE FROM projects
WHERE id = $1;


-- name: CountProjects :one
SELECT COUNT(*)
FROM projects;
