package mindeletions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinDeletions(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "example with three deletions",
			input:    []int{1, 1, 2, 2, 2, 3},
			expected: 3,
		},
		{
			name:     "example with one deletion",
			input:    []int{4, 4, 9, 4},
			expected: 1,
		},
		{
			name:     "two equal elements",
			input:    []int{1, 1},
			expected: 1,
		},
		{
			name:     "already sharp",
			input:    []int{1, 2, 3, 4},
			expected: 0,
		},
		{
			name:     "equal middle elements",
			input:    []int{1, 2, 2, 3},
			expected: 1,
		},
		{
			name:     "odd length with distinct values",
			input:    []int{1, 2, 3},
			expected: 0,
		},
		{
			name:     "all values equal",
			input:    []int{7, 7, 7, 7},
			expected: 3,
		},
		{
			name:     "multiple runs of equal values",
			input:    []int{1, 1, 1, 2, 2, 3},
			expected: 3,
		},
		{
			name:     "equal final elements",
			input:    []int{1, 2, 3, 3},
			expected: 1,
		},
		{
			name:     "nonadjacent duplicates are allowed",
			input:    []int{1, 2, 1, 2, 1},
			expected: 0,
		},
		{
			name:     "two distinct elements",
			input:    []int{1, 100},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, minDeletions(tt.input))
		})
	}
}
