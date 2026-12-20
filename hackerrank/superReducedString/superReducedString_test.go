package superreducedstring

import (
	"strings"
	"testing"
)

func TestSuperReducedString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "sample partial reduction", input: "aaabccddd", expected: "abd"},
		{name: "sample pair disappears", input: "aa", expected: "Empty String"},
		{name: "sample cascading reduction", input: "baab", expected: "Empty String"},
		{name: "single character", input: "a", expected: "a"},
		{name: "no adjacent duplicates", input: "abcxyz", expected: "abcxyz"},
		{name: "separated duplicates remain", input: "ababa", expected: "ababa"},
		{name: "pair at start", input: "aabc", expected: "bc"},
		{name: "pair at end", input: "abcc", expected: "ab"},
		{name: "pair in middle", input: "abbc", expected: "ac"},
		{name: "odd length run leaves one character", input: "aaaaa", expected: "a"},
		{name: "multiple pairs disappear", input: "aabbcc", expected: "Empty String"},
		{name: "nested pairs disappear", input: "abccba", expected: "Empty String"},
		{name: "cascade preserves surrounding characters", input: "xabccbay", expected: "xy"},
		{name: "odd run keeps surrounding duplicates separated", input: "abbba", expected: "aba"},
		{name: "maximum length identical characters", input: strings.Repeat("a", 100), expected: "Empty String"},
		{name: "maximum length alternating characters", input: strings.Repeat("ab", 50), expected: strings.Repeat("ab", 50)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := superReducedString(tt.input)
			if got != tt.expected {
				t.Errorf("superReducedString(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
