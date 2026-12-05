package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
)

func TestUserQueries(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()

	pool, err := Open(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, Migrate(ctx, pool))

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	q := db.New(tx)

	hash := "hash"
	created, err := q.CreateUser(ctx, db.CreateUserParams{
		Username:     "John_Doe",
		DisplayName:  "John Doe",
		Email:        "John@Example.com",
		PasswordHash: &hash,
	})
	require.NoError(t, err)
	require.Equal(t, "user", created.Role)
	require.Nil(t, created.LastLoginAt)

	byEmail, err := q.GetUserByLogin(ctx, "john@example.com")
	require.NoError(t, err)
	require.Equal(t, created.ID, byEmail.ID)

	byUsername, err := q.GetUserByLogin(ctx, "JOHN_DOE")
	require.NoError(t, err)
	require.Equal(t, created.ID, byUsername.ID)

	_, err = q.GetUserByLogin(ctx, "nobody")
	require.ErrorIs(t, err, pgx.ErrNoRows)

	require.NoError(t, q.UpdateLastLogin(ctx, created.ID))
	got, err := q.GetUserByID(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, got.LastLoginAt)

	_, err = q.CreateUser(ctx, db.CreateUserParams{
		Username:    "other",
		DisplayName: "Other",
		Email:       "JOHN@example.com",
	})
	var pgErr *pgconn.PgError
	require.True(t, errors.As(err, &pgErr))
	require.Equal(t, "23505", pgErr.Code)
	require.Equal(t, "users_email_key", pgErr.ConstraintName)
}
