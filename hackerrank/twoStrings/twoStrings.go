package twostrings

func twoStrings(s1 string, s2 string) string {
	s1Chars := map[rune]struct{}{}
	for _, s1Char := range s1 {
		s1Chars[s1Char] = struct{}{}
	}

	for _, s2Char := range s2 {
		_, ok := s1Chars[s2Char]
		if ok {
			return "YES"
		}
	}

	return "NO"
}
