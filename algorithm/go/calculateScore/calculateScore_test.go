package calculatescore

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalculateScore(t *testing.T) {
	tests := []struct {
		name     string
		word     string
		chars    string
		limits   []int
		expected int
	}{
		{
			name:     "example 1",
			word:     "aabbc",
			chars:    "abc",
			limits:   []int{2, 1, 3},
			expected: 4,
		},
		{
			name:     "example 2",
			word:     "aba",
			chars:    "abc",
			limits:   []int{1, 2, 5},
			expected: 2,
		},
		{
			name:     "example 3",
			word:     "leetcode",
			chars:    "etc",
			limits:   []int{2, 1, 2},
			expected: 4,
		},
		{
			name:     "single matching character",
			word:     "a",
			chars:    "a",
			limits:   []int{1},
			expected: 1,
		},
		{
			name:     "no matching characters",
			word:     "abc",
			chars:    "xyz",
			limits:   []int{1, 2, 3},
			expected: 0,
		},
		{
			name:     "occurrences exceed limit",
			word:     "zzzzz",
			chars:    "z",
			limits:   []int{2},
			expected: 2,
		},
		{
			name:     "limit exceeds occurrences",
			word:     "aaa",
			chars:    "a",
			limits:   []int{100},
			expected: 3,
		},
		{
			name:     "occurrences equal limits",
			word:     "abbccc",
			chars:    "abc",
			limits:   []int{1, 2, 3},
			expected: 6,
		},
		{
			name:     "limits follow chars order",
			word:     "aaabbc",
			chars:    "cba",
			limits:   []int{3, 1, 2},
			expected: 4,
		},
		{
			name:     "interleaved occurrences use independent limits",
			word:     "abacabad",
			chars:    "ab",
			limits:   []int{2, 1},
			expected: 3,
		},
		{
			name:     "all lowercase characters",
			word:     "abcdefghijklmnopqrstuvwxyz",
			chars:    "abcdefghijklmnopqrstuvwxyz",
			limits:   []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			expected: 26,
		},
		{
			name:     "maximum word length and limit",
			word:     strings.Repeat("z", 100),
			chars:    "z",
			limits:   []int{100},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, calculateScore(tt.word, tt.chars, tt.limits))
		})
	}
}
