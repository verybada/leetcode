package superdigit

func superDigit(n string, k int32) int32 {
	var sum int64
	for _, char := range n {
		sum += int64(char - '0')
	}
	sum *= int64(k)

	for sum >= 10 {
		var next int64
		for sum > 0 {
			next += sum % 10
			sum /= 10
		}
		sum = next
	}

	return int32(sum)
}
