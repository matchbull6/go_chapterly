package httpx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
)

func TestValidateFieldCodes(t *testing.T) {
	type input struct {
		Name  string   `json:"name" validate:"required"`
		Email string   `json:"email" validate:"omitempty,email"`
		Short string   `json:"short" validate:"omitempty,min=3"`
		Long  string   `json:"long" validate:"max=3"`
		Small int      `json:"small" validate:"omitempty,min=10"`
		Large int      `json:"large" validate:"max=10"`
		Kind  string   `json:"kind" validate:"omitempty,oneof=draft published"`
		Tags  []string `json:"tags" validate:"max=1"`
		URL   string   `json:"url" validate:"omitempty,url"`
	}

	tests := []struct {
		name  string
		in    input
		field string
		want  apperr.FieldError
	}{
		{"required", input{}, "name", apperr.FieldRequired()},
		{"email", input{Name: "a", Email: "nope"}, "email", apperr.FieldInvalidEmail()},
		{"string min", input{Name: "a", Short: "ab"}, "short", apperr.FieldTooShort(3)},
		{"string max counts runes", input{Name: "a", Long: "яяяя"}, "long", apperr.FieldTooLong(3)},
		{"number min", input{Name: "a", Small: 5}, "small", apperr.FieldTooSmall(10)},
		{"number max", input{Name: "a", Large: 11}, "large", apperr.FieldTooLarge(10)},
		{"oneof", input{Name: "a", Kind: "deleted"}, "kind", apperr.FieldNotAllowed([]string{"draft", "published"})},
		{"slice max counts items", input{Name: "a", Tags: []string{"x", "y"}}, "tags", apperr.FieldTooLong(1)},
		{"unknown tag", input{Name: "a", URL: "not a url"}, "url", apperr.FieldInvalid()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var appErr *apperr.Error
			require.ErrorAs(t, Validate(tt.in), &appErr)
			assert.Equal(t, apperr.Validation, appErr.Code)
			assert.Equal(t, map[string]apperr.FieldError{tt.field: tt.want}, appErr.Fields)
		})
	}
}
