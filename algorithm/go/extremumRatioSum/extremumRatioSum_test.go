package extremumratiosum

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtremumRatioSum(t *testing.T) {
	constantNums := make([]int, 100)
	alternatingNums := make([]int, 100)
	for i := range constantNums {
		constantNums[i] = 100
		alternatingNums[i] = 1
		if i%2 == 1 {
			alternatingNums[i] = 100
		}
	}

	tests := []struct {
		name     string
		nums     []int
		expected float64
	}{
		{
			name:     "example 1",
			nums:     []int{1, 3, 2},
			expected: 10.5,
		},
		{
			name:     "example 2 repeating decimal",
			nums:     []int{3, 7},
			expected: 2 + 7.0/3.0,
		},
		{
			name:     "example 3 all equal",
			nums:     []int{6, 6, 6, 6, 6},
			expected: 15,
		},
		{
			name:     "single minimum value",
			nums:     []int{1},
			expected: 1,
		},
		{
			name:     "single maximum value",
			nums:     []int{100},
			expected: 1,
		},
		{
			name:     "fractional ratio",
			nums:     []int{4, 7},
			expected: 3.75,
		},
		{
			name:     "strictly increasing",
			nums:     []int{1, 2, 4},
			expected: 11,
		},
		{
			name:     "strictly decreasing",
			nums:     []int{4, 2, 1},
			expected: 11,
		},
		{
			name:     "maximum inside subarray",
			nums:     []int{2, 8, 4},
			expected: 13,
		},
		{
			name:     "minimum inside subarray",
			nums:     []int{8, 2, 4},
			expected: 13,
		},
		{
			name:     "duplicate values with different extrema",
			nums:     []int{2, 2, 4},
			expected: 8,
		},
		{
			name:     "maximum length all equal",
			nums:     constantNums,
			expected: 5050,
		},
		{
			name:     "maximum length alternating extrema",
			nums:     alternatingNums,
			expected: 495100, // 100 singletons + 4950 longer subarrays with ratio 100.
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.InDelta(t, tt.expected, extremumRatioSum(tt.nums), 1e-5)
		})
	}
}
