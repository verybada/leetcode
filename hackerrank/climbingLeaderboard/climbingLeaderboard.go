package climbingleaderboard

func climbingLeaderboard(ranked []int32, player []int32) []int32 {
	uniqueRanked := []int32{}
	for i, score := range ranked {
		if i == 0 {
			uniqueRanked = append(uniqueRanked, score)
			continue
		}

		if score == ranked[i-1] {
			continue
		}

		uniqueRanked = append(uniqueRanked, score)
	}

	result := make([]int32, 0, len(player))
	lastComparedRankIndex := len(uniqueRanked) - 1
	for _, score := range player {
		for i := lastComparedRankIndex; i >= 0; i-- {
			rankedScore := uniqueRanked[i]
			if score < rankedScore {
				result = append(result, int32(i+2))
				lastComparedRankIndex = i
				break
			}

			if score == rankedScore {
				result = append(result, int32(i+1))
				lastComparedRankIndex = i
				break
			}
		}
	}

	for len(result) != len(player) {
		result = append(result, 1)
	}

	return result
}
