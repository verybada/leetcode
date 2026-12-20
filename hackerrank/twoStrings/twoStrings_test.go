package twostrings

import (
	"strings"
	"testing"
)

func TestTwoStrings(t *testing.T) {
	tests := []struct {
		name     string
		s1       string
		s2       string
		expected string
	}{
		{name: "sample shared characters", s1: "hello", s2: "world", expected: "YES"},
		{name: "sample no shared characters", s1: "hi", s2: "world", expected: "NO"},
		{name: "same single character", s1: "a", s2: "a", expected: "YES"},
		{name: "different single characters", s1: "a", s2: "z", expected: "NO"},
		{name: "single shared character is enough", s1: "abc", s2: "cde", expected: "YES"},
		{name: "common character at both ends", s1: "abcz", s2: "defz", expected: "YES"},
		{name: "common character at different positions", s1: "abc", s2: "dea", expected: "YES"},
		{name: "common character in middle", s1: "abc", s2: "dbe", expected: "YES"},
		{name: "identical strings", s1: "algorithm", s2: "algorithm", expected: "YES"},
		{name: "reversed strings", s1: "abc", s2: "cba", expected: "YES"},
		{name: "repeated shared character", s1: "aaaa", s2: "baaa", expected: "YES"},
		{name: "repeated disjoint characters", s1: "aaaa", s2: "zzzz", expected: "NO"},
		{name: "short first string", s1: "z", s2: "abcdefghijklmnopqrstuvwxyz", expected: "YES"},
		{name: "short second string", s1: "abcdefghijklmnopqrstuvwxyz", s2: "z", expected: "YES"},
		{name: "disjoint alphabet halves", s1: "abcdefghijklm", s2: "nopqrstuvwxyz", expected: "NO"},
		{name: "maximum length disjoint strings", s1: strings.Repeat("a", 100000), s2: strings.Repeat("z", 100000), expected: "NO"},
		{name: "maximum length shared last character", s1: strings.Repeat("a", 99999) + "z", s2: strings.Repeat("b", 99999) + "z", expected: "YES"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := twoStrings(tt.s1, tt.s2)
			if got != tt.expected {
				t.Errorf("twoStrings returned %q, want %q (input lengths: %d, %d)", got, tt.expected, len(tt.s1), len(tt.s2))
			}
		})
	}
}
