package happyladybugs

import "testing"

func TestHappyLadybugs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "sample rearrange multiple colors",
			input:    "RBY_YBR",
			expected: "YES",
		},
		{name: "sample singleton colors", input: "X_Y__X", expected: "NO"},
		{name: "sample only empty cells", input: "__", expected: "YES"},
		{name: "sample repeated color with empty cell", input: "B_RRBR", expected: "YES"},
		{name: "single empty cell", input: "_", expected: "YES"},
		{name: "single ladybug", input: "A", expected: "NO"},
		{name: "single ladybug with empty cells", input: "__A__", expected: "NO"},
		{name: "all colors occur once", input: "ABC_", expected: "NO"},
		{name: "pair without empty cell", input: "AA", expected: "YES"},
		{name: "one color without empty cell", input: "AAAAA", expected: "YES"},
		{name: "happy groups without empty cell", input: "AABBCCC", expected: "YES"},
		{name: "alternating colors without empty cell", input: "ABAB", expected: "NO"},
		{name: "matching ends are not adjacent", input: "ABBA", expected: "NO"},
		{name: "unhappy first ladybug", input: "ABBAA", expected: "NO"},
		{name: "unhappy last ladybug", input: "AABBA", expected: "NO"},
		{name: "unhappy interior ladybug", input: "AABCCBB", expected: "NO"},
		{name: "empty cell allows alternating colors to regroup", input: "ABAB_", expected: "YES"},
		{name: "empty cell separates matching pair", input: "A_A", expected: "YES"},
		{name: "empty cell at start", input: "_ABBA", expected: "YES"},
		{name: "singleton among repeated colors", input: "AABBC_", expected: "NO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := happyLadybugs(tt.input)
			if got != tt.expected {
				t.Errorf("happyLadybugs(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
