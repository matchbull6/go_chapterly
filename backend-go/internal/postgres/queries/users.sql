-- name: CreateUser :one
INSERT INTO users (username, display_name, email, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: GetUserByLogin :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg('login'))
   OR lower(username) = lower(sqlc.arg('login'));

-- name: UpdateLastLogin :exec
UPDATE users
SET last_login_at = now()
WHERE id = $1;

-- name: GetUserAccess :one
SELECT role, is_banned FROM users
WHERE id = $1;
