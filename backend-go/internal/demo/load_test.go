package demo_test

import (
	"context"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/demo"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

var books = []demo.Book{
	{Title: "Emma", Language: "en", Format: "ebook", Tags: []string{"courtship"}, Authors: []string{"Jane Austen"}},
	{Title: "Persuasion", Language: "en", Format: "ebook", Tags: []string{}, Authors: []string{"Jane Austen"}},
	{Title: "Белые ночи", Language: "ru", Format: "audiobook", Tags: []string{}, Authors: []string{"Fyodor Dostoyevsky", "Jane Austen"}},
}

func TestLoad(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)

	now := time.Now()
	res, err := demo.Load(ctx, tx, books, rand.New(rand.NewPCG(1, 2)), now)
	require.NoError(t, err)
	assert.Equal(t, demo.Result{Authors: 2, Books: 3}, res)

	var unpublished, outsideWindow, badGenreCount int
	require.NoError(t, tx.QueryRow(ctx, `
		SELECT
		  count(*) FILTER (WHERE NOT is_published OR public_id IS NULL),
		  count(*) FILTER (WHERE published_at > $1 OR published_at < $1 - interval '365 days'),
		  count(*) FILTER (WHERE (SELECT count(*) FROM book_genres bg WHERE bg.book_id = b.id) NOT BETWEEN 1 AND 3)
		FROM books b`, now).Scan(&unpublished, &outsideWindow, &badGenreCount))
	assert.Zero(t, unpublished)
	assert.Zero(t, outsideWindow)
	assert.Zero(t, badGenreCount)

	var owner, username, email, format string
	var authors int
	require.NoError(t, tx.QueryRow(ctx, `
		SELECT u.display_name, u.username, u.email, b.format,
		       (SELECT count(*) FROM book_authors WHERE book_id = b.id)
		FROM books b
		JOIN book_authors ba ON ba.book_id = b.id AND ba.is_owner
		JOIN users u ON u.id = ba.user_id
		WHERE b.title = 'Белые ночи'`).Scan(&owner, &username, &email, &format, &authors))
	assert.Equal(t, "Fyodor Dostoyevsky", owner)
	assert.Equal(t, "fyodor_dostoyevsky", username)
	assert.Equal(t, "fyodor_dostoyevsky@demo.invalid", email)
	assert.Equal(t, "audiobook", format)
	assert.Equal(t, 2, authors)

	_, err = demo.Load(ctx, tx, books, rand.New(rand.NewPCG(1, 2)), now)
	require.ErrorIs(t, err, demo.ErrBooksExist)
}

func TestLoadReusesDemoAuthors(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)

	_, err = demo.Load(ctx, tx, books, rand.New(rand.NewPCG(1, 2)), time.Now())
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "DELETE FROM books")
	require.NoError(t, err)

	res, err := demo.Load(ctx, tx, books, rand.New(rand.NewPCG(1, 2)), time.Now())
	require.NoError(t, err)
	assert.Equal(t, demo.Result{Authors: 2, Books: 3}, res)

	var demoUsers int
	require.NoError(t, tx.QueryRow(ctx,
		"SELECT count(*) FROM users WHERE email LIKE '%' || $1", demo.EmailDomain).Scan(&demoUsers))
	assert.Equal(t, 2, demoUsers)
}

func TestLoadRequiresGenres(t *testing.T) {
	_, err := demo.Load(context.Background(), testdb.Tx(t), books, rand.New(rand.NewPCG(1, 2)), time.Now())
	require.ErrorIs(t, err, demo.ErrNoGenres)
}
