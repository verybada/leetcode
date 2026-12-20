package timeinwords

import "testing"

func TestTimeInWords(t *testing.T) {
	tests := []struct {
		name     string
		h        int32
		m        int32
		expected string
	}{
		{name: "exact hour", h: 5, m: 0, expected: "five o'clock"},
		{name: "one oclock", h: 1, m: 0, expected: "one o'clock"},
		{name: "nine oclock", h: 9, m: 0, expected: "nine o'clock"},
		{name: "twelve oclock", h: 12, m: 0, expected: "twelve o'clock"},
		{name: "one minute past", h: 5, m: 1, expected: "one minute past five"},
		{name: "two minutes past", h: 5, m: 2, expected: "two minutes past five"},
		{name: "ten minutes past", h: 5, m: 10, expected: "ten minutes past five"},
		{name: "eleven minutes past", h: 2, m: 11, expected: "eleven minutes past two"},
		{name: "twelve minutes past", h: 3, m: 12, expected: "twelve minutes past three"},
		{name: "thirteen minutes past", h: 4, m: 13, expected: "thirteen minutes past four"},
		{name: "before quarter past", h: 6, m: 14, expected: "fourteen minutes past six"},
		{name: "quarter past", h: 5, m: 15, expected: "quarter past five"},
		{name: "after quarter past", h: 7, m: 16, expected: "sixteen minutes past seven"},
		{name: "seventeen minutes past", h: 8, m: 17, expected: "seventeen minutes past eight"},
		{name: "eighteen minutes past", h: 9, m: 18, expected: "eighteen minutes past nine"},
		{name: "nineteen minutes past", h: 10, m: 19, expected: "nineteen minutes past ten"},
		{name: "twenty minutes past", h: 11, m: 20, expected: "twenty minutes past eleven"},
		{name: "twenty one minutes past", h: 12, m: 21, expected: "twenty one minutes past twelve"},
		{name: "sample twenty eight minutes past", h: 5, m: 28, expected: "twenty eight minutes past five"},
		{name: "before half past", h: 5, m: 29, expected: "twenty nine minutes past five"},
		{name: "half past", h: 5, m: 30, expected: "half past five"},
		{name: "after half past", h: 5, m: 31, expected: "twenty nine minutes to six"},
		{name: "twenty minutes to", h: 5, m: 40, expected: "twenty minutes to six"},
		{name: "before quarter to", h: 5, m: 44, expected: "sixteen minutes to six"},
		{name: "quarter to", h: 5, m: 45, expected: "quarter to six"},
		{name: "after quarter to", h: 5, m: 46, expected: "fourteen minutes to six"},
		{name: "sample thirteen minutes to", h: 5, m: 47, expected: "thirteen minutes to six"},
		{name: "two minutes to", h: 5, m: 58, expected: "two minutes to six"},
		{name: "one minute to", h: 5, m: 59, expected: "one minute to six"},
		{name: "next hour is nine", h: 8, m: 45, expected: "quarter to nine"},
		{name: "next hour is twelve", h: 11, m: 59, expected: "one minute to twelve"},
		{name: "quarter to wraps twelve to one", h: 12, m: 45, expected: "quarter to one"},
		{name: "minutes to wraps twelve to one", h: 12, m: 59, expected: "one minute to one"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := timeInWords(tt.h, tt.m)
			if got != tt.expected {
				t.Errorf("timeInWords(%d, %d) = %q, want %q", tt.h, tt.m, got, tt.expected)
			}
		})
	}
}
