package climbingleaderboard

import (
	"reflect"
	"testing"
)

func TestClimbingLeaderboard(t *testing.T) {
	tests := []struct {
		name     string
		ranked   []int32
		player   []int32
		expected []int32
	}{
		{
			name:     "consecutive scores above first place",
			ranked:   []int32{100, 90, 80},
			player:   []int32{95, 110, 120, 130},
			expected: []int32{2, 1, 1, 1},
		},
		{
			name:     "sample with duplicate scores",
			ranked:   []int32{100, 100, 50, 40, 40, 20, 10},
			player:   []int32{5, 25, 50, 120},
			expected: []int32{6, 4, 2, 1},
		},
		{
			name:     "sample with exact matches",
			ranked:   []int32{100, 90, 90, 80, 75, 60},
			player:   []int32{50, 65, 77, 90, 102},
			expected: []int32{6, 5, 4, 2, 1},
		},
		{
			name:     "all ranked scores equal",
			ranked:   []int32{100, 100, 100},
			player:   []int32{50, 100, 150},
			expected: []int32{2, 1, 1},
		},
		{
			name:     "single ranked score",
			ranked:   []int32{50},
			player:   []int32{1, 50, 100},
			expected: []int32{2, 1, 1},
		},
		{
			name:     "repeated player scores",
			ranked:   []int32{100, 80, 60},
			player:   []int32{60, 60, 70, 80, 80, 100},
			expected: []int32{3, 3, 3, 2, 2, 1},
		},
		{
			name:     "each distinct score has consecutive rank",
			ranked:   []int32{100, 100, 80, 80, 60, 60},
			player:   []int32{60, 80, 100},
			expected: []int32{3, 2, 1},
		},
		{
			name:     "scores between ranks",
			ranked:   []int32{100, 80, 60, 40},
			player:   []int32{1, 50, 70, 90, 110},
			expected: []int32{5, 4, 3, 2, 1},
		},
		{
			name:     "maximum score",
			ranked:   []int32{1000000000, 1},
			player:   []int32{1, 999999999, 1000000000},
			expected: []int32{2, 2, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := climbingLeaderboard(tt.ranked, tt.player)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("climbingLeaderboard(%v, %v) = %v, want %v", tt.ranked, tt.player, got, tt.expected)
			}
		})
	}
}
