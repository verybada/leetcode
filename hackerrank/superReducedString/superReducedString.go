package superreducedstring

func superReducedString(s string) string {
	stack := []rune{}
	for _, char := range s {
		if len(stack) == 0 {
			stack = append(stack, char)
			continue
		}

		lastChar := stack[len(stack)-1]
		if char == lastChar {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, char)
		}
	}

	if len(stack) == 0 {
		return "Empty String"
	}

	return string(stack)
}
