-- name: CreateUser :one
INSERT INTO users (
    id,
    username,
    password_hash,
    created_at,
    updated_at
) VALUES (
    $1,
    $2,
    $3,
    NOW(),
    NOW()
)
RETURNING *;


-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1
LIMIT 1;


-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1
LIMIT 1;


-- name: ListUsers :many
SELECT *
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: UpdateUserPassword :one
UPDATE users
SET password_hash = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;


-- name: CountUsers :one
SELECT COUNT(*)
FROM users;

-- name: GetUserByGithubID :one
SELECT *
FROM users
WHERE github_id = $1
LIMIT 1;

-- name: LinkGithubToUser :one
UPDATE users
SET
    github_id = $2,
    github_login = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: UpdateUserInstallationID :one
UPDATE users
SET
    installation_id = $2,
    updated_at = NOW()
WHERE github_id = $1
RETURNING *;


-- name: RemoveUserInstallationID :one
UPDATE users
SET
    installation_id = NULL,
    updated_at = NOW()
WHERE github_id = $1
RETURNING *;


