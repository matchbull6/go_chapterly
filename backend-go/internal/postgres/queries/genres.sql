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

-- name: ListGenres :many
SELECT g.id, g.code, g.parent_id, g.position,
       COALESCE(l.name, e.name, g.code)::text AS name
FROM genres g
LEFT JOIN genre_names l ON l.genre_id = g.id AND l.locale = @locale::text
LEFT JOIN genre_names e ON e.genre_id = g.id AND e.locale = 'en'
ORDER BY g.parent_id NULLS FIRST, g.position, g.id;
