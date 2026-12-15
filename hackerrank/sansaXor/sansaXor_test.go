package sansaxor

import "testing"

func TestSansaXor(t *testing.T) {
	tests := []struct {
		name     string
		input    []int32
		expected int32
	}{
		{
			name:     "single element",
			input:    []int32{42},
			expected: 42,
		},
		{
			name:     "two elements cancel",
			input:    []int32{4, 5},
			expected: 0,
		},
		{
			name:     "sample odd length",
			input:    []int32{1, 2, 3},
			expected: 2,
		},
		{
			name:     "sample even length",
			input:    []int32{1, 2, 3, 4},
			expected: 0,
		},
		{
			name:     "only alternating positions contribute",
			input:    []int32{3, 100, 5, 200, 6},
			expected: 0,
		},
		{
			name:     "include final element in longer odd array",
			input:    []int32{1, 20, 2, 30, 4, 40, 8},
			expected: 15,
		},
		{
			name:     "repeated values cancel in pairs",
			input:    []int32{7, 7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "zero values",
			input:    []int32{0, 0, 0},
			expected: 0,
		},
		{
			name:     "large values",
			input:    []int32{1000000000, 1, 999999999},
			expected: 1023,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sansaXor(tt.input); got != tt.expected {
				t.Errorf("sansaXor(%v) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}
