-- +goose Up
DELETE FROM sessions;
ALTER TABLE sessions RENAME COLUMN refresh_token_hash TO token_hash;
ALTER TABLE sessions RENAME CONSTRAINT sessions_refresh_token_hash_key TO sessions_token_hash_key;
ALTER TABLE sessions ADD COLUMN retired_at timestamptz;

-- +goose Down
DELETE FROM sessions;
ALTER TABLE sessions DROP COLUMN retired_at;
ALTER TABLE sessions RENAME CONSTRAINT sessions_token_hash_key TO sessions_refresh_token_hash_key;
ALTER TABLE sessions RENAME COLUMN token_hash TO refresh_token_hash;
