-- name: CreateSession :exec
INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: DeleteSessionByHash :one
DELETE FROM sessions
WHERE refresh_token_hash = $1
RETURNING user_id, expires_at;

-- name: DeleteUserSessions :exec
DELETE FROM sessions
WHERE user_id = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at <= now();
