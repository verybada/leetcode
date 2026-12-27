package mindeletions

func minDeletions(nums []int) int {
	deletion := 0
	for i := 0; i < len(nums)-1; i++ {
		if nums[i] == nums[i+1] {
			deletion += 1
		}
	}

	return deletion
}
