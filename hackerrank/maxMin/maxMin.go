package maxmin

import (
	"sort"
)

func maxMin(k int32, arr []int32) int32 {
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] <= arr[j]
	})
	getUnfairenss := func(arr []int32) int32 {
		return arr[len(arr)-1] - arr[0]
	}

	unfairness := int32(0)
	for i := 0; i < len(arr)-int(k)+1; i++ {
		i := int32(i)
		target := getUnfairenss(arr[i : i+k])
		if i == 0 {
			unfairness = target
			continue
		}

		if target < unfairness {
			unfairness = target
		}
	}

	return unfairness
}
