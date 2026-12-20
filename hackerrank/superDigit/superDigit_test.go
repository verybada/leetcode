package superdigit

import (
	"strings"
	"testing"
)

func TestSuperDigit(t *testing.T) {
	tests := []struct {
		name     string
		n        string
		k        int32
		expected int32
	}{
		{name: "sample 148 repeated three times", n: "148", k: 3, expected: 3},
		{name: "sample 9875 repeated four times", n: "9875", k: 4, expected: 8},
		{name: "sample 123 repeated three times", n: "123", k: 3, expected: 9},
		{name: "smallest positive input", n: "1", k: 1, expected: 1},
		{name: "single digit unchanged", n: "7", k: 1, expected: 7},
		{name: "nine stays nine", n: "9", k: 1, expected: 9},
		{name: "single digit repeated", n: "5", k: 3, expected: 6},
		{name: "repetition count affects result", n: "10", k: 2, expected: 2},
		{name: "zeros contribute nothing", n: "10000", k: 1, expected: 1},
		{name: "digit sum already single digit", n: "123", k: 1, expected: 6},
		{name: "multiple digit sum rounds", n: "9875", k: 1, expected: 2},
		{name: "repetition requires further reduction", n: "19", k: 2, expected: 2},
		{name: "positive multiple of nine returns nine", n: "99", k: 2, expected: 9},
		{name: "number exceeds int64", n: "99999999999999999999", k: 1, expected: 9},
		{name: "maximum repetition count", n: "1", k: 100000, expected: 1},
		{name: "maximum length with trailing zeros", n: "1" + strings.Repeat("0", 99999), k: 1, expected: 1},
		{name: "maximum length and repetition exceed int32 sum", n: strings.Repeat("9", 100000), k: 100000, expected: 9},
		{name: "large nonmultiple of nine sum", n: strings.Repeat("1", 100000), k: 100000, expected: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := superDigit(tt.n, tt.k)
			if got != tt.expected {
				t.Errorf("superDigit with n length %d and k %d = %d, want %d", len(tt.n), tt.k, got, tt.expected)
			}
		})
	}
}
