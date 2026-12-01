package extralongfactorials

import (
	"fmt"
	"math/big"
)

func extraLongFactorials(n int32) {
	result := big.NewInt(1)
	multiplier := new(big.Int)
	for i := int64(2); i <= int64(n); i++ {
		multiplier.SetInt64(i)
		result.Mul(result, multiplier)
	}

	fmt.Println(result.String())
}
