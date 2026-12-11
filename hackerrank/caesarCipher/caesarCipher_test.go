package caesarcipher

import "testing"

func TestCaesarCipher(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		shift    int32
		expected string
	}{
		{
			name:     "sample mixed case and hyphen",
			input:    "middle-Outz",
			shift:    2,
			expected: "okffng-Qwvb",
		},
		{
			name:     "lowercase alphabet wraps",
			input:    "abcdefghijklmnopqrstuvwxyz",
			shift:    2,
			expected: "cdefghijklmnopqrstuvwxyzab",
		},
		{
			name:     "uppercase alphabet wraps",
			input:    "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			shift:    2,
			expected: "CDEFGHIJKLMNOPQRSTUVWXYZAB",
		},
		{
			name:     "zero shift",
			input:    "Abc-XyZ_123!",
			shift:    0,
			expected: "Abc-XyZ_123!",
		},
		{
			name:     "full rotation",
			input:    "Abc-XyZ_123!",
			shift:    26,
			expected: "Abc-XyZ_123!",
		},
		{
			name:     "multiple full rotations",
			input:    "Az-By",
			shift:    52,
			expected: "Az-By",
		},
		{
			name:     "shift beyond one rotation",
			input:    "Az-zA",
			shift:    27,
			expected: "Ba-aB",
		},
		{
			name:     "shift by twenty five",
			input:    "Abc-Xyz",
			shift:    25,
			expected: "Zab-Wxy",
		},
		{
			name:     "maximum shift",
			input:    "abc-XYZ",
			shift:    100,
			expected: "wxy-TUV",
		},
		{
			name:     "digits and punctuation stay unchanged",
			input:    "09-_:;@[]`{}~!",
			shift:    7,
			expected: "09-_:;@[]`{}~!",
		},
		{
			name:     "single letter wraps",
			input:    "z",
			shift:    1,
			expected: "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := caesarCipher(tt.input, tt.shift)
			if got != tt.expected {
				t.Errorf("caesarCipher(%q, %d) = %q, want %q", tt.input, tt.shift, got, tt.expected)
			}
		})
	}
}
