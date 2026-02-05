package piscine

func ConcatAlternate(slice1, slice2 []int) []int {
	len1, len2 := len(slice1), len(slice2)
	result := []int{}

	start1 := true
	if len2 > len1 {
		start1 = false
	}

	i, j := 0, 0
	for i < len1 || j < len2 {
		if start1 && i < len1 {
			result = append(result, slice1[i])
			i++
		} else if !start1 && j < len2 {
			result = append(result, slice2[j])
			j++
		}

		start1 = !start1
	}

	return result
}
