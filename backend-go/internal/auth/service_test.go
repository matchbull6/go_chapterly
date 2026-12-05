package auth_test

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/auth"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

func newService(t *testing.T) *auth.Service {
	return auth.NewService(db.New(testdb.Tx(t)), bcrypt.MinCost)
}

func TestRegister(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)

	user, err := svc.Register(ctx, auth.RegisterParams{
		DisplayName: "  Jane Doe  ",
		Email:       "jane@example.com",
		Password:    "secret123",
	})
	require.NoError(t, err)

	assert.Regexp(t, regexp.MustCompile(`^id\d{9}$`), user.Username)
	assert.Equal(t, "Jane Doe", user.DisplayName)
	assert.Equal(t, "jane@example.com", user.Email)
	assert.Equal(t, "user", user.Role)
	require.NotNil(t, user.PasswordHash)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte("secret123")))
}

func TestRegisterEmailTaken(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)

	_, err := svc.Register(ctx, auth.RegisterParams{DisplayName: "A", Email: "taken@example.com", Password: "secret123"})
	require.NoError(t, err)

	_, err = svc.Register(ctx, auth.RegisterParams{DisplayName: "B", Email: "TAKEN@example.com", Password: "secret123"})
	assert.Equal(t, apperr.Conflict, appError(t, err).Code)
}

func TestRegisterInvalid(t *testing.T) {
	tests := []struct {
		name   string
		params auth.RegisterParams
		field  string
	}{
		{
			name:   "blank display name",
			params: auth.RegisterParams{DisplayName: "   ", Email: "a@example.com", Password: "secret123"},
			field:  "display_name",
		},
		{
			name:   "password longer than 72 bytes",
			params: auth.RegisterParams{DisplayName: "A", Email: "a@example.com", Password: strings.Repeat("я", 37)},
			field:  "password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newService(t).Register(context.Background(), tt.params)
			appErr := appError(t, err)
			assert.Equal(t, apperr.Validation, appErr.Code)
			assert.Contains(t, appErr.Fields, tt.field)
		})
	}
}

func appError(t *testing.T, err error) *apperr.Error {
	t.Helper()
	var appErr *apperr.Error
	require.True(t, errors.As(err, &appErr), "want *apperr.Error, got %v", err)
	return appErr
}
