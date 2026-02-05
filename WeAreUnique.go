package piscine

func WeAreUnique(str1, str2 string) int {
	if str1 == "" && str2 == "" {
		return -1
	}

	unique1 := make(map[rune]bool)
	unique2 := make(map[rune]bool)

	for _, c := range str1 {
		unique1[c] = true
	}

	for _, c := range str2 {
		unique2[c] = true
	}

	count := 0

	for c := range unique1 {
		if !unique2[c] {
			count++
		}
	}

	for c := range unique2 {
		if !unique1[c] {
			count++
		}
	}

	return count
}
