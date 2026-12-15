package sansaxor

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSansaXor(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{
			name:     "TODO",
			input:    0,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.input)
		})
	}
}
