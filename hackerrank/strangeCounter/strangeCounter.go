package strangecounter

func strangeCounter(t int64) int64 {
	start := int64(1)
	value := int64(3)
	for t >= start {
		if t == start {
			return value
		}
		start += value
		value *= 2
	}

	return int64(start - t)
}
