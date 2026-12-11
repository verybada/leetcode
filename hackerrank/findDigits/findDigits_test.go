package finddigits

import "testing"

func TestFindDigits(t *testing.T) {
	tests := []struct {
		name     string
		input    int32
		expected int32
	}{
		{
			name:     "sample all digits divide",
			input:    12,
			expected: 2,
		},
		{
			name:     "sample repeated digits and zero",
			input:    1012,
			expected: 3,
		},
		{
			name:     "two dividing digits",
			input:    123,
			expected: 2,
		},
		{
			name:     "single digit",
			input:    7,
			expected: 1,
		},
		{
			name:     "count each repeated digit",
			input:    111,
			expected: 3,
		},
		{
			name:     "no digits divide",
			input:    23,
			expected: 0,
		},
		{
			name:     "skip trailing zeros",
			input:    1000,
			expected: 1,
		},
		{
			name:     "mixed dividing and nondividing digits",
			input:    246,
			expected: 2,
		},
		{
			name:     "upper input boundary",
			input:    1000000000,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findDigits(tt.input)
			if got != tt.expected {
				t.Errorf("findDigits(%d) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}
