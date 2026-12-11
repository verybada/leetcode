package weighteduniformstrings

func weightedUniformStrings(s string, queries []int32) []string {
	values := map[int]struct{}{}
	var prevChar rune
	count := 0
	for _, char := range s {
		if prevChar != char {
			count = 1
		} else {
			count += 1
		}

		values[int(char-'a'+1)*count] = struct{}{}
		prevChar = char
	}

	answers := make([]string, len(queries))
	for index, query := range queries {
		_, ok := values[int(query)]
		if ok {
			answers[index] = "Yes"
		} else {
			answers[index] = "No"
		}
	}
	return answers
}
