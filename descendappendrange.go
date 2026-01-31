package piscine

func DescendAppendRange(max, min int) []int {
	// Initialize an empty slice of integers
	var res []int

	// If max is less than or equal to min, return the empty slice
	if max <= min {
		return res
	}

	// Loop starting from max, descending until we are just above min
	// We use > min because min is excluded
	for i := max; i > min; i-- {
		res = append(res, i)
	}

	return res
}
