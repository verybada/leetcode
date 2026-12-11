package decentnumber

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestDecentNumber(t *testing.T) {
	tests := []struct {
		name     string
		input    int32
		expected string
	}{
		{
			name:     "single digit is impossible",
			input:    1,
			expected: "-1",
		},
		{
			name:     "two digits are impossible",
			input:    2,
			expected: "-1",
		},
		{
			name:     "smallest all fives number",
			input:    3,
			expected: "555",
		},
		{
			name:     "four digits are impossible",
			input:    4,
			expected: "-1",
		},
		{
			name:     "smallest all threes number",
			input:    5,
			expected: "33333",
		},
		{
			name:     "multiple groups of fives",
			input:    6,
			expected: "555555",
		},
		{
			name:     "seven digits are impossible",
			input:    7,
			expected: "-1",
		},
		{
			name:     "smallest mixed number",
			input:    8,
			expected: "55533333",
		},
		{
			name:     "ten digits require all threes",
			input:    10,
			expected: "3333333333",
		},
		{
			name:     "sample eleven digits",
			input:    11,
			expected: "55555533333",
		},
		{
			name:     "mixed number needs ten threes",
			input:    13,
			expected: "5553333333333",
		},
		{
			name:     "prefer all fives over all threes",
			input:    15,
			expected: "555555555555555",
		},
		{
			name:     "maximize leading fives among mixed solutions",
			input:    20,
			expected: strings.Repeat("5", 15) + "33333",
		},
		{
			name:     "maximum input length",
			input:    100000,
			expected: strings.Repeat("5", 99990) + strings.Repeat("3", 10),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := os.CreateTemp(t.TempDir(), "stdout-*")
			if err != nil {
				t.Fatal(err)
			}
			defer output.Close()

			originalStdout := os.Stdout
			os.Stdout = output
			defer func() { os.Stdout = originalStdout }()

			decentNumber(tt.input)
			os.Stdout = originalStdout

			if _, err := output.Seek(0, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(output)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.expected+"\n" {
				if len(tt.expected) > 100 {
					t.Errorf("decentNumber(%d) output differs from expected number and newline (got %d bytes, want %d)", tt.input, len(got), len(tt.expected)+1)
				} else {
					t.Errorf("decentNumber(%d) printed %q, want %q", tt.input, got, tt.expected+"\n")
				}
			}
		})
	}
}
