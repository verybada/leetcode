package simulatearray

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimulateArray(t *testing.T) {
	decreasingNums := make([]int, 100)
	decreasingExpected := make([]int, 100)
	for i := range decreasingNums {
		decreasingNums[i] = 100 - i
		decreasingExpected[i] = 100 - i
	}

	tests := []struct {
		name     string
		nums     []int
		k        int
		expected []int
	}{
		{
			name:     "example 1",
			nums:     []int{3, 1, 2, 4, 2},
			k:        1,
			expected: []int{3, 0, 2, 5, 2},
		},
		{
			name:     "example 2",
			nums:     []int{1, 1, 2, 2},
			k:        2,
			expected: []int{-1, -1, 2, 2},
		},
		{
			name:     "equal pair uses values before the step",
			nums:     []int{1, 1},
			k:        1,
			expected: []int{0, 1},
		},
		{
			name:     "next step uses the previous result",
			nums:     []int{1, 1},
			k:        2,
			expected: []int{-1, 2},
		},
		{
			name:     "increasing pair updates both endpoints",
			nums:     []int{1, 2},
			k:        1,
			expected: []int{0, 3},
		},
		{
			name:     "decreasing pair stays unchanged",
			nums:     []int{2, 1},
			k:        3,
			expected: []int{2, 1},
		},
		{
			name:     "both rules cancel for the middle element",
			nums:     []int{1, 2, 3},
			k:        3,
			expected: []int{-2, 2, 6},
		},
		{
			name:     "equal neighbors decrement but do not increment",
			nums:     []int{5, 5, 5},
			k:        1,
			expected: []int{4, 4, 5},
		},
		{
			name:     "equal neighbors diverge over multiple steps",
			nums:     []int{5, 5, 5},
			k:        2,
			expected: []int{3, 3, 6},
		},
		{
			name:     "local maximum increases",
			nums:     []int{2, 5, 2},
			k:        2,
			expected: []int{0, 7, 2},
		},
		{
			name:     "local minimum decreases",
			nums:     []int{5, 1, 5},
			k:        2,
			expected: []int{5, -1, 7},
		},
		{
			name:     "maximum steps can exceed original value bounds",
			nums:     []int{1, 100},
			k:        100,
			expected: []int{-99, 200},
		},
		{
			name:     "maximum length decreasing array stays unchanged",
			nums:     decreasingNums,
			k:        100,
			expected: decreasingExpected,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, simulateArray(tt.nums, tt.k))
		})
	}
}
