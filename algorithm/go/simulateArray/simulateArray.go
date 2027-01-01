package simulatearray

func simulateArray(nums []int, k int) []int {
	updated := make([]int, len(nums))
	copy(updated, nums)
	for ; k > 0; k-- {
		for i, value := range nums {
			change := 0
			if i > 0 && value > nums[i-1] {
				change++
			}

			if i < len(nums)-1 && value <= nums[i+1] {
				change--
			}

			updated[i] += change
		}
		copy(nums, updated)
	}
	return updated
}
