package maxmin

import "testing"

func TestMaxMin(t *testing.T) {
	tests := []struct {
		name     string
		k        int32
		arr      []int32
		expected int32
	}{
		{
			name:     "sample three elements",
			k:        3,
			arr:      []int32{10, 100, 300, 200, 1000, 20, 30},
			expected: 20,
		},
		{
			name:     "sample four elements",
			k:        4,
			arr:      []int32{1, 2, 3, 4, 10, 20, 30, 40, 100, 200},
			expected: 3,
		},
		{name: "sample duplicate pair", k: 2, arr: []int32{1, 2, 1, 2, 1}, expected: 0},
		{name: "minimum array length", k: 2, arr: []int32{9, 2}, expected: 7},
		{name: "two equal elements", k: 2, arr: []int32{5, 5}, expected: 0},
		{name: "choose all elements", k: 4, arr: []int32{8, 1, 6, 3}, expected: 7},
		{name: "all elements equal", k: 3, arr: []int32{7, 7, 7, 7, 7}, expected: 0},
		{name: "descending input", k: 3, arr: []int32{100, 30, 20, 10}, expected: 20},
		{name: "best window at start", k: 3, arr: []int32{100, 3, 50, 1, 2}, expected: 2},
		{name: "best window in middle", k: 3, arr: []int32{100, 12, 1, 11, 50, 10}, expected: 2},
		{name: "best window at end", k: 3, arr: []int32{100, 1, 102, 20, 101}, expected: 2},
		{name: "enough duplicate values for zero range", k: 3, arr: []int32{8, 4, 1, 4, 9, 4}, expected: 0},
		{name: "duplicates fewer than k", k: 3, arr: []int32{9, 4, 1, 4, 10}, expected: 3},
		{name: "equal best ranges", k: 3, arr: []int32{7, 1, 5, 3, 9}, expected: 4},
		{name: "choose all but one element", k: 4, arr: []int32{100, 4, 1, 3, 2}, expected: 3},
		{name: "full value range", k: 2, arr: []int32{1000000000, 0}, expected: 1000000000},
		{name: "close values near maximum", k: 3, arr: []int32{1000000000, 0, 999999998, 999999999}, expected: 2},
		{name: "zero values", k: 2, arr: []int32{9, 0, 5, 0}, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxMin(tt.k, tt.arr)
			if got != tt.expected {
				t.Errorf("maxMin(%d, %v) = %d, want %d", tt.k, tt.arr, got, tt.expected)
			}
		})
	}
}
