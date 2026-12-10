-- name: BooksExist :one
SELECT EXISTS (SELECT 1 FROM books);

-- name: CreateBook :one
INSERT INTO books (title, description, tags, language, format, form, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: PublishBook :one
UPDATE books
SET is_published = true,
    public_id    = COALESCE(public_id, nextval('books_public_id_seq')),
    published_at = COALESCE(published_at, @now::timestamptz),
    updated_at   = @now::timestamptz
WHERE id = @id
RETURNING public_id;

-- name: AddBookAuthor :exec
INSERT INTO book_authors (book_id, user_id, position, is_owner)
VALUES ($1, $2, $3, $4);

-- name: AddBookGenre :exec
INSERT INTO book_genres (book_id, genre_id)
VALUES ($1, $2);

-- name: CountCatalogBooks :one
SELECT count(*) FROM books
WHERE is_published AND NOT is_hidden;

-- name: ListCatalogBooks :many
SELECT id, public_id, title, cover_key, language, format, form, status,
       is_exclusive, is_18_plus, is_ai_generated, price, published_at, updated_at
FROM books
WHERE is_published AND NOT is_hidden
ORDER BY
  CASE WHEN @sort::text = 'published_at' THEN published_at END DESC,
  updated_at DESC,
  id DESC
LIMIT @lim::int OFFSET @off::bigint;

-- name: GetCatalogBook :one
SELECT id, public_id, title, description, cover_key, tags, language, original_language,
       format, form, status, is_exclusive, is_18_plus, is_ai_generated, download_access,
       price, published_at, updated_at
FROM books
WHERE (id = sqlc.narg(id) OR public_id = sqlc.narg(public_id))
  AND is_published AND NOT is_hidden;

-- name: ListBooksAuthors :many
SELECT ba.book_id, u.id, u.username, u.display_name, u.avatar_key
FROM book_authors ba
JOIN users u ON u.id = ba.user_id
WHERE ba.book_id = ANY (@book_ids::uuid[])
ORDER BY ba.book_id, ba.position;

-- name: ListBooksGenres :many
SELECT bg.book_id, g.id, g.code, g.parent_id, g.position,
       COALESCE(l.name, e.name, g.code)::text AS name
FROM book_genres bg
JOIN genres g ON g.id = bg.genre_id
LEFT JOIN genre_names l ON l.genre_id = g.id AND l.locale = @locale::text
LEFT JOIN genre_names e ON e.genre_id = g.id AND e.locale = 'en'
WHERE bg.book_id = ANY (@book_ids::uuid[])
ORDER BY bg.book_id, g.parent_id NULLS FIRST, g.position, g.id;
