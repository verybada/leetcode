package encryption

import (
	"testing"
)

func TestEncryption(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "sample have a nice day",
			input:    "haveaniceday",
			expected: "hae and via ecy",
		},
		{
			name:     "sample feed the dog",
			input:    "feedthedog",
			expected: "fto ehg ee dd",
		},
		{
			name:     "sample chill out",
			input:    "chillout",
			expected: "clu hlt io",
		},
		{
			name:     "remove spaces before computing grid",
			input:    "have a nice day",
			expected: "hae and via ecy",
		},
		{
			name:     "single character",
			input:    "a",
			expected: "a",
		},
		{
			name:     "single row",
			input:    "ab",
			expected: "a b",
		},
		{
			name:     "perfect square",
			input:    "abcdefghi",
			expected: "adg beh cfi",
		},
		{
			name:     "one character beyond perfect square",
			input:    "abcdefghij",
			expected: "aei bfj cg dh",
		},
		{
			name:     "increase row count to fit input",
			input:    "abcdefg",
			expected: "adg be cf",
		},
		{
			name:     "repeated characters",
			input:    "aaaaaa",
			expected: "aa aa aa",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := encryption(tt.input)
			if got != tt.expected {
				t.Errorf("encryption(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
