package decentnumber

import (
	"fmt"
	"strings"
)

func decentNumber(n int32) {
	fives := 0

	for n-3 >= 0 {
		fives += 1
		n -= 3
	}

	for n%5 != 0 && fives > 0 {
		fives -= 1
		n += 3
	}

	if n%5 != 0 {
		fmt.Println("-1")
		return
	}

	threes := int(n / 5)
	fmt.Println(strings.Repeat("555", fives) + strings.Repeat("33333", threes))
}
