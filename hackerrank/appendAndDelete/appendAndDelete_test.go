package appendanddelete

import (
	"strings"
	"testing"
)

func TestAppendAndDelete(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		t        string
		k        int32
		expected string
	}{
		{
			name:     "sample replace suffix",
			s:        "hackerhappy",
			t:        "hackerrank",
			k:        9,
			expected: "Yes",
		},
		{
			name:     "sample delete from empty string",
			s:        "aba",
			t:        "aba",
			k:        7,
			expected: "Yes",
		},
		{
			name:     "sample insufficient operations",
			s:        "ashley",
			t:        "ash",
			k:        2,
			expected: "No",
		},
		{
			name:     "append to source prefix",
			s:        "abc",
			t:        "abcde",
			k:        2,
			expected: "Yes",
		},
		{
			name:     "delete to target prefix",
			s:        "abcde",
			t:        "abc",
			k:        2,
			expected: "Yes",
		},
		{
			name:     "extra operations can be spent in pairs",
			s:        "abc",
			t:        "abd",
			k:        4,
			expected: "Yes",
		},
		{
			name:     "odd surplus before reaching empty is impossible",
			s:        "abc",
			t:        "abd",
			k:        3,
			expected: "No",
		},
		{
			name:     "equal strings allow paired operations",
			s:        "abc",
			t:        "abc",
			k:        2,
			expected: "Yes",
		},
		{
			name:     "equal strings cannot spend one operation",
			s:        "abc",
			t:        "abc",
			k:        1,
			expected: "No",
		},
		{
			name:     "no common prefix exact operations",
			s:        "abc",
			t:        "def",
			k:        6,
			expected: "Yes",
		},
		{
			name:     "no common prefix insufficient operations",
			s:        "abc",
			t:        "def",
			k:        5,
			expected: "No",
		},
		{
			name:     "odd surplus allowed after deleting whole source",
			s:        "abc",
			t:        "def",
			k:        7,
			expected: "Yes",
		},
		{
			name:     "common suffix cannot be preserved",
			s:        "abc",
			t:        "xbc",
			k:        2,
			expected: "No",
		},
		{
			name:     "single character rebuild with empty deletion",
			s:        "a",
			t:        "a",
			k:        3,
			expected: "Yes",
		},
		{
			name:     "long strings insufficient operations",
			s:        strings.Repeat("a", 100),
			t:        strings.Repeat("b", 100),
			k:        100,
			expected: "No",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := appendAndDelete(tt.s, tt.t, tt.k); got != tt.expected {
				t.Errorf("appendAndDelete(%q, %q, %d) = %q, want %q", tt.s, tt.t, tt.k, got, tt.expected)
			}
		})
	}
}
