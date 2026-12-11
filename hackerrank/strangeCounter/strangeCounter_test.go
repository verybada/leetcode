package strangecounter

import "testing"

func TestStrangeCounter(t *testing.T) {
	tests := []struct {
		name     string
		input    int64
		expected int64
	}{
		{
			name:     "first cycle starts",
			input:    1,
			expected: 3,
		},
		{
			name:     "first cycle counts down",
			input:    2,
			expected: 2,
		},
		{
			name:     "first cycle ends",
			input:    3,
			expected: 1,
		},
		{
			name:     "second cycle starts",
			input:    4,
			expected: 6,
		},
		{
			name:     "second cycle counts down",
			input:    5,
			expected: 5,
		},
		{
			name:     "second cycle ends",
			input:    9,
			expected: 1,
		},
		{
			name:     "third cycle starts",
			input:    10,
			expected: 12,
		},
		{
			name:     "third cycle counts down",
			input:    15,
			expected: 7,
		},
		{
			name:     "third cycle ends",
			input:    21,
			expected: 1,
		},
		{
			name:     "fourth cycle starts",
			input:    22,
			expected: 24,
		},
		{
			name:     "large cycle starts",
			input:    824633720830,
			expected: 824633720832,
		},
		{
			name:     "maximum time",
			input:    1000000000000,
			expected: 649267441662,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strangeCounter(tt.input)
			if got != tt.expected {
				t.Errorf("strangeCounter(%d) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}
