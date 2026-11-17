package lengthoflastword

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLengthOfLastWord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "two words",
			input:    "Hello World",
			expected: 5,
		},
		{
			name:     "leading trailing and repeated spaces",
			input:    "   fly me   to   the moon  ",
			expected: 4,
		},
		{
			name:     "last word is longest",
			input:    "luffy is still joyboy",
			expected: 6,
		},
		{
			name:     "single character",
			input:    "a",
			expected: 1,
		},
		{
			name:     "single word",
			input:    "Hello",
			expected: 5,
		},
		{
			name:     "single word with trailing spaces",
			input:    "Hello   ",
			expected: 5,
		},
		{
			name:     "single word with leading spaces",
			input:    "   Hello",
			expected: 5,
		},
		{
			name:     "single character last word",
			input:    "Hello a",
			expected: 1,
		},
		{
			name:     "multiple spaces between words",
			input:    "Hello   Go",
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, lengthOfLastWord(tt.input))
		})
	}
}
