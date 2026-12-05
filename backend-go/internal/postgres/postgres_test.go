package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/postgres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

func TestOpenAndMigrate(t *testing.T) {
	url := testdb.URL(t)
	ctx := context.Background()

	pool, err := postgres.Open(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	require.NoError(t, postgres.Migrate(ctx, pool))
	require.NoError(t, postgres.Migrate(ctx, pool))

	var exists bool
	err = pool.QueryRow(ctx, "SELECT to_regclass('public.users') IS NOT NULL").Scan(&exists)
	require.NoError(t, err)
	require.True(t, exists)
}
