package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fastParams = PasswordParams{Memory: 64, Time: 1, Threads: 1}

func TestPasswordHashVerify(t *testing.T) {
	ctx := context.Background()
	h := newPasswordHasher(fastParams, 1)

	encoded, err := h.hash(ctx, "secret123")
	require.NoError(t, err)
	assert.Regexp(t, `^\$argon2id\$v=19\$m=64,t=1,p=1\$`, encoded)

	ok, err := h.verify(ctx, encoded, "secret123")
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.verify(ctx, encoded, "secret124")
	require.NoError(t, err)
	assert.False(t, ok)

	again, err := h.hash(ctx, "secret123")
	require.NoError(t, err)
	assert.NotEqual(t, encoded, again)
}

func TestPasswordVerifyUsesStoredParams(t *testing.T) {
	ctx := context.Background()
	encoded, err := newPasswordHasher(PasswordParams{Memory: 128, Time: 2, Threads: 1}, 1).hash(ctx, "secret123")
	require.NoError(t, err)

	ok, err := newPasswordHasher(fastParams, 1).verify(ctx, encoded, "secret123")
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestPasswordVerifyMalformed(t *testing.T) {
	h := newPasswordHasher(fastParams, 1)
	for _, encoded := range []string{
		"",
		"$2a$12$abcdefghijklmnopqrstuuJ8e9jHkKJqPZ0hJxk2rS8bqJ0o6mH6",
		"$argon2i$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA",
		"$argon2id$v=16$m=64,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA",
		"$argon2id$v=19$m=x,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaA",
		"$argon2id$v=19$m=64,t=1,p=1$!!!$aGFzaA",
		"$argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$",
	} {
		_, err := h.verify(context.Background(), encoded, "secret123")
		assert.ErrorIs(t, err, errMalformedHash, encoded)
	}
}

func TestPasswordHashWaitsForSlot(t *testing.T) {
	h := newPasswordHasher(fastParams, 1)
	h.slots <- struct{}{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := h.hash(ctx, "secret123")
	assert.ErrorIs(t, err, context.Canceled)
}
