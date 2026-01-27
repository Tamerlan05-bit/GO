package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}

	// определить направление по первой ненулевой разнице
	var dir int
	for i := 0; i < len(a)-1; i++ {
		dir = f(a[i], a[i+1])
		if dir != 0 {
			break
		}
	}

	if dir == 0 {
		return true // все элементы равны
	}

	for i := 0; i < len(a)-1; i++ {
		diff := f(a[i], a[i+1])
		if diff*dir < 0 {
			return false // нарушен порядок
		}
	}

	return true
}
