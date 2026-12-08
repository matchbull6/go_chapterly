package httpx

import (
	"encoding/json"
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
		Plain string   `json:"plain" validate:"nocontrol"`
	}

	tests := []struct {
		name string
		in   input
		want string
	}{
		{"required", input{}, `{"name":{"code":"required"}}`},
		{"email", input{Name: "a", Email: "nope"}, `{"email":{"code":"invalid_email"}}`},
		{"string min", input{Name: "a", Short: "ab"}, `{"short":{"code":"too_short","params":{"min":3}}}`},
		{"string max counts runes", input{Name: "a", Long: "яяяя"}, `{"long":{"code":"too_long","params":{"max":3}}}`},
		{"number min", input{Name: "a", Small: 5}, `{"small":{"code":"too_small","params":{"min":10}}}`},
		{"number max", input{Name: "a", Large: 11}, `{"large":{"code":"too_large","params":{"max":10}}}`},
		{"oneof", input{Name: "a", Kind: "deleted"}, `{"kind":{"code":"not_allowed","params":{"allowed":["draft","published"]}}}`},
		{"slice max counts items", input{Name: "a", Tags: []string{"x", "y"}}, `{"tags":{"code":"too_long","params":{"max":1}}}`},
		{"unknown tag", input{Name: "a", URL: "not a url"}, `{"url":{"code":"invalid"}}`},
		{"control character", input{Name: "a", Plain: "line\nbreak"}, `{"plain":{"code":"invalid"}}`},
		{"c1 control character", input{Name: "a", Plain: "x\u0085"}, `{"plain":{"code":"invalid"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var appErr *apperr.Error
			require.ErrorAs(t, Validate(tt.in), &appErr)
			assert.Equal(t, apperr.Validation, appErr.Code)
			got, err := json.Marshal(appErr.Fields)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}
