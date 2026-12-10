package genres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

func TestSeedCreatesGenreTree(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)

	res, err := genres.Seed(ctx, tx)
	require.NoError(t, err)
	require.Equal(t, genres.SeedResult{GenresCreated: true, NamesAdded: 146}, res)

	var total, roots, nested, withoutBothNames int
	require.NoError(t, tx.QueryRow(ctx, `
		SELECT
		  count(*),
		  count(*) FILTER (WHERE g.parent_id IS NULL),
		  count(*) FILTER (WHERE p.parent_id IS NOT NULL),
		  count(*) FILTER (WHERE (SELECT count(*) FROM genre_names n WHERE n.genre_id = g.id) <> 2)
		FROM genres g
		LEFT JOIN genres p ON p.id = g.parent_id`).Scan(&total, &roots, &nested, &withoutBothNames))
	require.Equal(t, 73, total)
	require.Equal(t, 23, roots)
	require.Zero(t, nested)
	require.Zero(t, withoutBothNames)

	var position int16
	require.NoError(t, tx.QueryRow(ctx,
		"SELECT position FROM genres WHERE code = 'cyberpunk'").Scan(&position))
	require.Equal(t, int16(4), position)
}

func TestSeedAddsOnlyMissingNames(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)

	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, `
		DELETE FROM genre_names WHERE locale = 'ru'
		  AND genre_id = (SELECT id FROM genres WHERE code = 'wuxia')`)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `
		UPDATE genre_names SET name = 'Fantasy worlds' WHERE locale = 'en'
		  AND genre_id = (SELECT id FROM genres WHERE code = 'fantasy')`)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "DELETE FROM genres WHERE code = 'cyberpunk'")
	require.NoError(t, err)

	res, err := genres.Seed(ctx, tx)
	require.NoError(t, err)
	require.Equal(t, genres.SeedResult{GenresCreated: false, NamesAdded: 1}, res)

	require.Equal(t, "Уся", genreName(t, tx, "wuxia", "ru"))
	require.Equal(t, "Fantasy worlds", genreName(t, tx, "fantasy", "en"))

	var cyberpunk bool
	require.NoError(t, tx.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM genres WHERE code = 'cyberpunk')").Scan(&cyberpunk))
	require.False(t, cyberpunk)
}

func genreName(t *testing.T, tx pgx.Tx, code, locale string) string {
	t.Helper()
	var name string
	require.NoError(t, tx.QueryRow(context.Background(), `
		SELECT n.name FROM genre_names n
		JOIN genres g ON g.id = n.genre_id
		WHERE g.code = $1 AND n.locale = $2`, code, locale).Scan(&name))
	return name
}
