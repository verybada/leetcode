package lengthoflastword

func lengthOfLastWord(s string) int {
	tail := -1
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ' ' {
			if tail != -1 {
				return tail - i
			}
			continue
		}

		if tail == -1 {
			tail = i
		}
	}

	return tail + 1
}
