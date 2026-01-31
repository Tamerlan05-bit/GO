package piscine

func Unmatch(a []int) int {
	for _, v := range a {
		count := 0
		for _, v2 := range a {
			if v == v2 {
				count++
			}
		}
		if count%2 != 0 {
			return v
		}
	}
	return -1
}
