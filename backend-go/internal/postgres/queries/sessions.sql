-- name: CreateSession :exec
INSERT INTO sessions (user_id, token_hash, user_agent, ip, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetSessionAccess :one
SELECT s.id, s.user_id, s.expires_at, s.created_at, u.role, u.is_banned
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash
  AND s.expires_at > now()
  AND s.created_at > @created_after;

-- name: ExtendSession :execrows
UPDATE sessions
SET expires_at = @expires_at
WHERE id = @id
  AND retired_at IS NULL;

-- name: RetireSession :exec
UPDATE sessions
SET retired_at = now(),
    expires_at = LEAST(expires_at, @expires_at::timestamptz)
WHERE token_hash = @token_hash
  AND retired_at IS NULL;

-- name: DeleteSessionByHash :exec
DELETE FROM sessions
WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions
WHERE user_id = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at <= now();
