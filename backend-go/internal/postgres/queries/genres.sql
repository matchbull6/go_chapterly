-- name: GenresExist :one
SELECT EXISTS (SELECT 1 FROM genres);

-- name: CreateGenre :one
INSERT INTO genres (code, parent_id, position)
VALUES ($1, $2, $3)
RETURNING id;

-- name: AddMissingGenreName :execrows
INSERT INTO genre_names (genre_id, locale, name)
SELECT id, @locale::text, @name::text FROM genres WHERE code = @code
ON CONFLICT (genre_id, locale) DO NOTHING;
