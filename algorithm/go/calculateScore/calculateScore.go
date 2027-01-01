package calculatescore

func calculateScore(word string, chars string, limits []int) int {
	frequencyMap := map[rune]int{}
	for _, char := range word {
		_, ok := frequencyMap[char]
		if !ok {
			frequencyMap[char] = 0
		}
		frequencyMap[char] += 1
	}

	score := 0
	for index, char := range chars {
		maxCount := limits[index]
		count, ok := frequencyMap[char]
		if !ok {
			continue
		}

		score += min(maxCount, count)
	}
	return score
}
