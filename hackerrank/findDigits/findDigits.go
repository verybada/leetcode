package finddigits

import "fmt"

func findDigits(n int32) int32 {
	strNumbers := fmt.Sprintf("%d", n)
	var count int32
	for _, strNumber := range strNumbers {
		number := strNumber - '0'
		if number == 0 {
			continue
		} else if n%number == 0 {
			count += 1
		}
	}
	return count
}
