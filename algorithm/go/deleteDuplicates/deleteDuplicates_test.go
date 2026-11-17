package deleteduplicates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeleteDuplicates(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "empty list",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "single node",
			input:    []int{1},
			expected: []int{1},
		},
		{
			name:     "remove duplicated value entirely",
			input:    []int{1, 1, 2},
			expected: []int{2},
		},
		{
			name:     "duplicates at both ends",
			input:    []int{1, 1, 2, 3, 3},
			expected: []int{2},
		},
		{
			name:     "first example",
			input:    []int{1, 2, 3, 3, 4, 4, 5},
			expected: []int{1, 2, 5},
		},
		{
			name:     "second example",
			input:    []int{1, 1, 1, 2, 3},
			expected: []int{2, 3},
		},
		{
			name:     "all distinct",
			input:    []int{-2, -1, 0, 1, 2},
			expected: []int{-2, -1, 0, 1, 2},
		},
		{
			name:     "two equal nodes",
			input:    []int{1, 1},
			expected: []int{},
		},
		{
			name:     "all equal",
			input:    []int{5, 5, 5, 5},
			expected: []int{},
		},
		{
			name:     "duplicates at beginning",
			input:    []int{1, 1, 1, 2, 3},
			expected: []int{2, 3},
		},
		{
			name:     "duplicates in middle",
			input:    []int{1, 2, 2, 2, 3},
			expected: []int{1, 3},
		},
		{
			name:     "duplicates at end",
			input:    []int{1, 2, 3, 3, 3},
			expected: []int{1, 2},
		},
		{
			name:     "consecutive duplicate groups",
			input:    []int{-100, -100, -1, -1, -1, 0, 0, 100, 100},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dummy := &ListNode{}
			tail := dummy
			for _, value := range tt.input {
				tail.Next = &ListNode{Val: value}
				tail = tail.Next
			}

			got := deleteDuplicates(dummy.Next)
			for i, value := range tt.expected {
				require.NotNil(t, got, "missing node at index %d", i)
				require.Equal(t, value, got.Val, "node at index %d", i)
				got = got.Next
			}
			require.Nil(t, got, "list should end after expected nodes")
		})
	}
}
