package piscine

func DescendAppendRange(max, min int) []int {
	// Initialize as an empty slice literal []int{}, not a nil slice
	res := []int{}

	if max <= min {
		return res
	}

	for i := max; i > min; i-- {
		res = append(res, i)
	}

	return res
}
