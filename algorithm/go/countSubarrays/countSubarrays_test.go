package countsubarrays

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountSubarrays(t *testing.T) {
	allEqual := make([]int, 100000)
	allDistinct := make([]int, 100000)
	for i := range allEqual {
		allEqual[i] = 1
		allDistinct[i] = i + 1
	}

	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "example 1 overlapping subarrays",
			nums:     []int{1, 2, 1, 2, 1},
			expected: 3,
		},
		{
			name:     "example 2 three equal values",
			nums:     []int{2, 2, 2},
			expected: 2,
		},
		{
			name:     "example 3 all distinct",
			nums:     []int{1, 2, 3},
			expected: 0,
		},
		{
			name:     "single element is not a valid pair",
			nums:     []int{1},
			expected: 0,
		},
		{
			name:     "two equal elements",
			nums:     []int{5, 5},
			expected: 1,
		},
		{
			name:     "two different elements",
			nums:     []int{1, 2},
			expected: 0,
		},
		{
			name:     "equal endpoints separated by distinct values",
			nums:     []int{7, 1, 2, 3, 7},
			expected: 1,
		},
		{
			name:     "interior values may repeat",
			nums:     []int{1, 2, 2, 1},
			expected: 2,
		},
		{
			name:     "exclude endpoints enclosing extra copies",
			nums:     []int{3, 3, 3, 3},
			expected: 3,
		},
		{
			name:     "separate repeated groups",
			nums:     []int{1, 1, 2, 2, 3, 3},
			expected: 3,
		},
		{
			name:     "multiple interleaved repeated values",
			nums:     []int{1, 2, 3, 1, 2, 3, 1, 2, 3},
			expected: 6,
		},
		{
			name:     "maximum element value",
			nums:     []int{1000000000, 1, 1000000000},
			expected: 1,
		},
		{
			name:     "maximum length all equal",
			nums:     allEqual,
			expected: 99999,
		},
		{
			name:     "maximum length all distinct",
			nums:     allDistinct,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, countSubarrays(tt.nums))
		})
	}
}
