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
