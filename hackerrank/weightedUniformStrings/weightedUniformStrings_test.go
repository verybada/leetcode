package weighteduniformstrings

import (
	"reflect"
	"strings"
	"testing"
)

func TestWeightedUniformStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		queries  []int32
		expected []string
	}{
		{
			name:     "sample abccddde",
			input:    "abccddde",
			queries:  []int32{1, 3, 12, 5, 9, 10},
			expected: []string{"Yes", "Yes", "Yes", "Yes", "No", "No"},
		},
		{
			name:     "sample multiple repeated runs",
			input:    "aaabbbbcccddd",
			queries:  []int32{9, 7, 8, 12, 5},
			expected: []string{"Yes", "No", "Yes", "Yes", "No"},
		},
		{
			name:     "single letter",
			input:    "a",
			queries:  []int32{1, 2, 26},
			expected: []string{"Yes", "No", "No"},
		},
		{
			name:     "highest letter weight and run prefixes",
			input:    "zzz",
			queries:  []int32{26, 52, 78, 1, 27, 104},
			expected: []string{"Yes", "Yes", "Yes", "No", "No", "No"},
		},
		{
			name:     "reset weight when letter changes",
			input:    "abbc",
			queries:  []int32{3, 4, 5, 6},
			expected: []string{"Yes", "Yes", "No", "No"},
		},
		{
			name:     "do not combine separated runs",
			input:    "aabaa",
			queries:  []int32{1, 2, 3, 4},
			expected: []string{"Yes", "Yes", "No", "No"},
		},
		{
			name:     "alternating letters have only single letter weights",
			input:    "ababa",
			queries:  []int32{1, 2, 3, 4, 5},
			expected: []string{"Yes", "Yes", "No", "No", "No"},
		},
		{
			name:     "preserve query order and duplicates",
			input:    "cc",
			queries:  []int32{6, 2, 3, 6},
			expected: []string{"Yes", "No", "Yes", "Yes"},
		},
		{
			name:     "maximum length uniform run",
			input:    strings.Repeat("z", 100000),
			queries:  []int32{2600000, 2599974, 2599999, 2600026},
			expected: []string{"Yes", "Yes", "No", "No"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := weightedUniformStrings(tt.input, tt.queries)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("weightedUniformStrings with queries %v = %v, want %v", tt.queries, got, tt.expected)
			}
		})
	}
}
