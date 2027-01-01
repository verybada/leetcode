package extremumratiosum

func extremumRatioSum(nums []int) float64 {
	var score float64
	for i := 0; i < len(nums); i++ {
		minValue := nums[i]
		maxValue := nums[i]
		for j := i; j < len(nums); j++ {
			minValue = min(minValue, nums[j])
			maxValue = max(maxValue, nums[j])
			score += float64(maxValue) / float64(minValue)
		}
	}

	return score
}
