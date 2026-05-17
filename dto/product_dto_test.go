package dto_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pphee/productapi/dto"
)

func TestParseUpdateBody(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantErr     bool
		wantUpdates map[string]any
	}{
		{
			name:        "success — name only",
			body:        `{"name":"hello"}`,
			wantUpdates: map[string]any{"name": "hello"},
		},
		{
			name:        "success — null description",
			body:        `{"description":null}`,
			wantUpdates: map[string]any{"description": nil},
		},
		{
			name:        "success — description absent not in updates",
			body:        `{"name":"x"}`,
			wantUpdates: map[string]any{"name": "x"},
		},
		{
			name:        "success — all fields",
			body:        `{"name":"A","description":"B","sale_price":5.5,"price":10.0}`,
			wantUpdates: map[string]any{"name": "A", "description": "B", "sale_price": 5.5, "price": 10.0},
		},
		{
			name:        "success — null sale_price",
			body:        `{"sale_price":null}`,
			wantUpdates: map[string]any{"sale_price": nil},
		},
		{
			name:        "success — empty object",
			body:        `{}`,
			wantUpdates: map[string]any{},
		},
		{
			name:    "invalid input — malformed JSON",
			body:    `not json`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dto.ParseUpdateBody([]byte(tc.body))
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantUpdates, got.Updates)
		})
	}
}
