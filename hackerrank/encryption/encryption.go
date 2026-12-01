package encryption

import (
	"math"
	"strings"
)

func encryption(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	length := len(s)
	value := math.Sqrt(float64(length))
	rows := int(value)
	columns := int(math.Ceil(value))

	if rows*columns < length {
		rows += 1
	}

	matrix := make([][]rune, rows)
	for i := range matrix {
		matrix[i] = make([]rune, columns)
	}

	for i, char := range s {
		matrix[i/columns][i%columns] = char
	}

	words := make([]string, 0, columns)
	for i := 0; i < columns; i++ {
		word := strings.Builder{}
		for j := 0; j < rows; j++ {
			if matrix[j][i] == 0 {
				continue
			}
			word.WriteRune(matrix[j][i])
		}
		words = append(words, word.String())
	}

	return strings.Join(words, " ")
}
