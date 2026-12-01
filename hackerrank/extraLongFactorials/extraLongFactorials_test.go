package extralongfactorials

import (
	"io"
	"os"
	"testing"
)

func TestExtraLongFactorials(t *testing.T) {
	tests := []struct {
		name     string
		input    int32
		expected string
	}{
		{
			name:     "zero factorial",
			input:    0,
			expected: "1\n",
		},
		{
			name:     "one factorial",
			input:    1,
			expected: "1\n",
		},
		{
			name:     "first multiplication",
			input:    2,
			expected: "2\n",
		},
		{
			name:     "small factorial",
			input:    5,
			expected: "120\n",
		},
		{
			name:     "largest factorial fitting int64",
			input:    20,
			expected: "2432902008176640000\n",
		},
		{
			name:     "factorial exceeding int64",
			input:    21,
			expected: "51090942171709440000\n",
		},
		{
			name:     "sample",
			input:    25,
			expected: "15511210043330985984000000\n",
		},
		{
			name:     "maximum input",
			input:    100,
			expected: "93326215443944152681699238856266700490715968264381621468592963895217599993229915608941463976156518286253697920827223758251185210916864000000000000000000000000\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Do not run in parallel: capturing output changes process-wide stdout.
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			defer writer.Close()
			originalStdout := os.Stdout
			defer func() { os.Stdout = originalStdout }()
			os.Stdout = writer

			extraLongFactorials(tt.input)

			os.Stdout = originalStdout
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			output, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != tt.expected {
				t.Errorf("extraLongFactorials(%d) printed %q, want %q", tt.input, output, tt.expected)
			}
		})
	}
}
