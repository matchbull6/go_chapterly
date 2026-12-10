-- name: UpsertDemoUser :one
INSERT INTO users (username, display_name, email)
VALUES ($1, $2, $3)
ON CONFLICT ((lower(email))) DO UPDATE SET display_name = EXCLUDED.display_name
RETURNING id;
