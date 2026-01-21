package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Step 1: convert nbr in baseFrom to int
	num := 0
	baseFromLen := len(baseFrom)
	for _, c := range nbr {
		// find index of c in baseFrom
		var val int
		for i, b := range baseFrom {
			if b == c {
				val = i
				break
			}
		}
		num = num*baseFromLen + val
	}

	// Step 2: handle zero case
	if num == 0 {
		return string(baseTo[0])
	}

	// Step 3: convert int to baseTo string
	baseToLen := len(baseTo)
	res := ""
	for num > 0 {
		digit := num % baseToLen
		res = string(baseTo[digit]) + res
		num /= baseToLen
	}

	return res
}
