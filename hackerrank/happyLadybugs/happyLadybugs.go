package happyladybugs

func happyLadybugs(b string) string {
	if len(b) == 1 && b[0] != '_' {
		return "NO"
	}

	counts := map[rune]int{}
	hasSpace := false
	for _, char := range b {
		if char == '_' {
			hasSpace = true
			continue
		}

		count, ok := counts[char]
		if !ok {
			count = 0
			counts[char] = count
		}
		counts[char] += 1
	}

	if hasSpace {
		for _, count := range counts {
			if count < 2 {
				return "NO"
			}
		}
		return "YES"
	}

	for index := range b {
		if index == 0 {
			if b[index] != b[index+1] {
				return "NO"
			}
			continue
		}

		if index == len(b)-1 {
			if b[index] != b[index-1] {
				return "NO"
			}
			continue
		}

		if b[index] != b[index-1] && b[index] != b[index+1] {
			return "NO"
		}
	}
	return "YES"
}
