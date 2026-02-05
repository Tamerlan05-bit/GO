package piscine

func RevConcatAlternate(slice1, slice2 []int) []int {
	reverse := func(s []int) []int {
		r := make([]int, len(s))
		for i := 0; i < len(s); i++ {
			r[i] = s[len(s)-1-i]
		}
		return r
	}

	r1 := reverse(slice1)
	r2 := reverse(slice2)
	res := []int{}

	len1, len2 := len(r1), len(r2)

	i, j := 0, 0

	for len1-i != len2-j && i < len1 && j < len2 {
		if len1-i > len2-j {
			res = append(res, r1[i])
			i++
		} else {
			res = append(res, r2[j])
			j++
		}
	}

	for i < len1 && j < len2 {
		res = append(res, r1[i])
		i++
		res = append(res, r2[j])
		j++
	}

	for i < len1 {
		res = append(res, r1[i])
		i++
	}
	for j < len2 {
		res = append(res, r2[j])
		j++
	}

	return res
}
