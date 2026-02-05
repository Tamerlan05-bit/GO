package piscine

func Slice(a []string, nbrs ...int) []string {
	if len(nbrs) == 0 {
		return nil
	}

	start, end := 0, len(a)

	if nbrs[0] >= 0 {
		start = nbrs[0]
	} else {
		start = len(a) + nbrs[0]
	}

	if len(nbrs) > 1 {
		if nbrs[1] >= 0 {
			end = nbrs[1]
		} else {
			end = len(a) + nbrs[1]
		}
	}

	if start < 0 {
		start = 0
	}
	if end > len(a) {
		end = len(a)
	}

	if start >= end {
		return nil
	}

	return a[start:end]
}
