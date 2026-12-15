package candies

func candies(n int32, arr []int32) int64 {
	count := int(n)
	dist := make([]int64, count)

	for i := 0; i < count; i++ {
		dist[i] = 1
	}

	for i := 1; i < count; i++ {
		if arr[i] > arr[i-1] {
			dist[i] = dist[i-1] + 1
		}
	}

	for i := count - 2; i >= 0; i-- {
		if arr[i] > arr[i+1] && dist[i+1]+1 > dist[i] {
			dist[i] = dist[i+1] + 1
		}
	}

	var totalCandies int64
	for _, c := range dist {
		totalCandies += c
	}
	return totalCandies
}
