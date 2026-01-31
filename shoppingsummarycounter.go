package piscine

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f'
}

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := make([]rune, 0)

	flush := func() {
		if len(word) > 0 {
			result[string(word)]++
			word = word[:0]
		}
	}

	for _, r := range str {
		if isSpace(r) {
			flush()
		} else {
			word = append(word, r)
		}
	}

	flush()
	return result
}
