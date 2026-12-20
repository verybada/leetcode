package timeinwords

import "fmt"

func timeInWords(h int32, m int32) string {
	hours := map[int32]string{
		1:  "one",
		2:  "two",
		3:  "three",
		4:  "four",
		5:  "five",
		6:  "six",
		7:  "seven",
		8:  "eight",
		9:  "nine",
		10: "ten",
		11: "eleven",
		12: "twelve",
		13: "one",
	}
	minutes := map[int32]string{
		1:  "one",
		2:  "two",
		3:  "three",
		4:  "four",
		5:  "five",
		6:  "six",
		7:  "seven",
		8:  "eight",
		9:  "nine",
		10: "ten",
		11: "eleven",
		12: "twelve",
		13: "thirteen",
		14: "fourteen",
		15: "fifteen",
		16: "sixteen",
		17: "seventeen",
		18: "eighteen",
		19: "nineteen",
		20: "twenty",
		21: "twenty one",
		22: "twenty two",
		23: "twenty three",
		24: "twenty four",
		25: "twenty five",
		26: "twenty six",
		27: "twenty seven",
		28: "twenty eight",
		29: "twenty nine",
		30: "thirty",
	}

	getMinute := func(minute int32) string {
		if minute == 1 {
			return "minute"
		}
		return "minutes"
	}

	switch m {
	case 0:
		return fmt.Sprintf("%s o' clock", hours[h])
	case 15:
		return fmt.Sprintf("quarter past %s", hours[h])
	case 30:
		return fmt.Sprintf("half past %s", hours[h])
	case 45:
		return fmt.Sprintf("quarter to %s", hours[h+1])
	default:
		if m > 30 {
			return fmt.Sprintf("%s %s to %s", minutes[60-m], getMinute(60-m), hours[h+1])
		} else {
			return fmt.Sprintf("%s %s past %s", minutes[m], getMinute(m), hours[h])
		}
	}
}
