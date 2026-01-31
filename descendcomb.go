package piscine

func Unmatch(a []int) int {
	count := make(map[int]int)

	for _, v := range a {
		count[v]++
	}

	for _, v := range a {
		if count[v] == 1 {
			return v
		}
	}

	return -1
}
