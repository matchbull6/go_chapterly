package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

func createUser(t *testing.T, tx pgx.Tx, username string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := tx.QueryRow(context.Background(), `
		INSERT INTO users (username, display_name, email)
		VALUES ($1, $1, $1 || '@example.com')
		RETURNING id`, username).Scan(&id)
	require.NoError(t, err)
	return id
}

func createBook(t *testing.T, tx pgx.Tx) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := tx.QueryRow(context.Background(), `
		INSERT INTO books (title, language) VALUES ('T', 'en') RETURNING id`).Scan(&id)
	require.NoError(t, err)
	return id
}

func TestBookTitlesSortIndependentOfServerLocale(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)

	titles := []string{"Яблоко", "apple", "Ёж", "Zebra", "ежевика", "Banana"}
	for _, title := range titles {
		_, err := tx.Exec(ctx, `INSERT INTO books (title, language) VALUES ($1, 'ru')`, title)
		require.NoError(t, err)
	}

	rows, err := tx.Query(ctx, "SELECT title FROM books ORDER BY title")
	require.NoError(t, err)
	sorted, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)

	require.Equal(t, []string{"apple", "Banana", "Zebra", "Ёж", "ежевика", "Яблоко"}, sorted)
}

func TestBookPublicIDIsAssignedOnFirstPublish(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)

	setPublished := func(id uuid.UUID, published bool) *int64 {
		var publicID *int64
		require.NoError(t, tx.QueryRow(ctx, `
			UPDATE books
			SET is_published = $2,
			    public_id = CASE WHEN $2 THEN COALESCE(public_id, nextval('books_public_id_seq')) ELSE public_id END,
			    published_at = CASE WHEN $2 THEN COALESCE(published_at, now()) ELSE published_at END
			WHERE id = $1
			RETURNING public_id`, id, published).Scan(&publicID))
		return publicID
	}

	first, draft, second := createBook(t, tx), createBook(t, tx), createBook(t, tx)
	require.Nil(t, setPublished(draft, false))

	firstID := setPublished(first, true)
	secondID := setPublished(second, true)
	require.NotNil(t, firstID)
	require.NotNil(t, secondID)
	require.Greater(t, *secondID, *firstID)

	require.Equal(t, firstID, setPublished(first, false))
	require.Equal(t, firstID, setPublished(first, true))
}

func TestBookOwnershipTransfer(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	felix, sergey := createUser(t, tx, "felix"), createUser(t, tx, "sergey")
	book := createBook(t, tx)

	_, err := tx.Exec(ctx, `
		INSERT INTO book_authors (book_id, user_id, position, is_owner)
		VALUES ($1, $2, 0, true), ($1, $3, 1, false)`, book, felix, sergey)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, `UPDATE book_authors SET is_owner = false WHERE book_id = $1 AND is_owner`, book)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `UPDATE book_authors SET is_owner = true WHERE book_id = $1 AND user_id = $2`, book, sergey)
	require.NoError(t, err)

	var owner uuid.UUID
	require.NoError(t, tx.QueryRow(ctx, `
		SELECT user_id FROM book_authors WHERE book_id = $1 AND is_owner`, book).Scan(&owner))
	require.Equal(t, sergey, owner)
}

func TestBookConstraints(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	felix, sergey := createUser(t, tx, "felix"), createUser(t, tx, "sergey")
	book := createBook(t, tx)

	var series uuid.UUID
	require.NoError(t, tx.QueryRow(ctx, `
		INSERT INTO series (owner_id, title) VALUES ($1, 'Saga') RETURNING id`,
		felix).Scan(&series))

	tests := []struct {
		name       string
		sql        string
		args       []any
		code       string
		constraint string
	}{
		{
			name: "published book has a public id",
			sql:  `INSERT INTO books (title, language, is_published) VALUES ('T', 'en', true)`,
			code: "23514", constraint: "books_published_has_public_id",
		},
		{
			name: "public id is unique",
			sql:  `INSERT INTO books (title, language, public_id, published_at) VALUES ('A', 'en', 7, now()), ('B', 'en', 7, now())`,
			code: "23505", constraint: "books_public_id_key",
		},
		{
			name: "public id and publish date go together",
			sql:  `INSERT INTO books (title, language, public_id) VALUES ('T', 'en', 7)`,
			code: "23514", constraint: "books_published_at_with_public_id",
		},
		{
			name: "language is a two-letter code",
			sql:  `INSERT INTO books (title, language) VALUES ('T', 'rus')`,
			code: "23514", constraint: "books_language_check",
		},
		{
			name: "original language differs from language",
			sql:  `INSERT INTO books (title, language, original_language) VALUES ('T', 'ru', 'ru')`,
			code: "23514", constraint: "books_original_language_check",
		},
		{
			name: "translation is not a form",
			sql:  `INSERT INTO books (title, language, form) VALUES ('T', 'ru', 'translation')`,
			code: "23514", constraint: "books_form_check",
		},
		{
			name: "download access is all or none",
			sql:  `INSERT INTO books (title, language, download_access) VALUES ('T', 'ru', 'friends')`,
			code: "23514", constraint: "books_download_access_check",
		},
		{
			name: "a book has at most one owner",
			sql: `INSERT INTO book_authors (book_id, user_id, position, is_owner)
			      VALUES ($1, $2, 0, true), ($1, $3, 1, true)`,
			args: []any{book, felix, sergey},
			code: "23505", constraint: "book_authors_one_owner_idx",
		},
		{
			name: "series number is positive",
			sql:  `INSERT INTO book_series (book_id, series_id, number, position) VALUES ($1, $2, 0, 0)`,
			args: []any{book, series},
			code: "23514", constraint: "book_series_number_check",
		},
		{
			name: "one series per position",
			sql: `WITH other AS (INSERT INTO series (owner_id, title) VALUES ($3, 'Other') RETURNING id)
			      INSERT INTO book_series (book_id, series_id, position)
			      VALUES ($1, $2, 0), ($1, (SELECT id FROM other), 0)`,
			args: []any{book, series, felix},
			code: "23505", constraint: "book_series_book_id_position_key",
		},
		{
			name: "genre code is snake case",
			sql:  `INSERT INTO genres (code) VALUES ('Sci-Fi')`,
			code: "23514", constraint: "genres_code_check",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sp, err := tx.Begin(ctx)
			require.NoError(t, err)
			defer func() { _ = sp.Rollback(ctx) }()

			_, err = sp.Exec(ctx, tt.sql, tt.args...)
			var pgErr *pgconn.PgError
			require.True(t, errors.As(err, &pgErr), "expected a database error, got %v", err)
			require.Equal(t, tt.code, pgErr.Code)
			require.Equal(t, tt.constraint, pgErr.ConstraintName)
		})
	}
}
