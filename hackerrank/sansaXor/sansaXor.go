package sansaxor

func sansaXor(arr []int32) int32 {
	var result int32
	if len(arr)%2 == 0 {
		return 0
	}

	for i := 0; i < len(arr); i += 2 {
		result ^= arr[i]
	}
	return result
}
