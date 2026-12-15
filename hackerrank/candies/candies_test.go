package candies

import "testing"

func TestCandies(t *testing.T) {
	tests := []struct {
		name     string
		input    []int32
		expected int64
	}{
		{
			name:     "sample equal adjacent ratings",
			input:    []int32{1, 2, 2},
			expected: 4,
		},
		{
			name:     "sample mixed slopes",
			input:    []int32{2, 4, 2, 6, 1, 7, 8, 9, 2, 1},
			expected: 19,
		},
		{
			name:     "sample alternating ratings",
			input:    []int32{2, 4, 3, 5, 2, 6, 4, 5},
			expected: 12,
		},
		{
			name:     "single child",
			input:    []int32{5},
			expected: 1,
		},
		{
			name:     "equal ratings",
			input:    []int32{3, 3, 3, 3},
			expected: 4,
		},
		{
			name:     "strictly increasing",
			input:    []int32{1, 2, 3, 4, 5},
			expected: 15,
		},
		{
			name:     "strictly decreasing",
			input:    []int32{5, 4, 3, 2, 1},
			expected: 15,
		},
		{
			name:     "valley",
			input:    []int32{2, 1, 2},
			expected: 5,
		},
		{
			name:     "peak keeps longer increasing slope",
			input:    []int32{1, 2, 3, 4, 2},
			expected: 11,
		},
		{
			name:     "peak follows longer decreasing slope",
			input:    []int32{1, 4, 3, 2, 1},
			expected: 11,
		},
		{
			name:     "equal ratings separate slopes",
			input:    []int32{1, 2, 2, 1},
			expected: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := candies(int32(len(tt.input)), tt.input); got != tt.expected {
				t.Errorf("candies(%v) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCandiesLargeTotal(t *testing.T) {
	const n = 100000
	for _, descending := range []bool{false, true} {
		name := "increasing"
		if descending {
			name = "decreasing"
		}
		t.Run(name, func(t *testing.T) {
			ratings := make([]int32, n)
			for i := range ratings {
				if descending {
					ratings[i] = int32(n - i)
				} else {
					ratings[i] = int32(i + 1)
				}
			}
			const expected int64 = 5000050000
			if got := candies(n, ratings); got != expected {
				t.Errorf("candies with %s ratings = %d, want %d", name, got, expected)
			}
		})
	}
}
