package countsubarrays

func countSubarrays(nums []int) int {
	seen := map[int]bool{}
	count := 0
	for _, num := range nums {
		if seen[num] {
			count += 1
		} else {
			seen[num] = true
		}
	}

	return count
}

func countSubarraysTLE(nums []int) int {
	count := 0
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if isValid(nums[i : j+1]) {
				count++
			}
		}
	}
	return count
}

func isValid(nums []int) bool {
	head := 0
	for i, num := range nums {
		switch i {
		case 0:
			head = num
		case len(nums) - 1:
			return head == num
		default:
			if head == num {
				return false
			}
		}
	}
	return false
}
