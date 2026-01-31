package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""

	for _, r := range str {
		if r == ' ' {
			if word != "" {
				result[word]++
				word = ""
			}
		} else {
			word += string(r)
		}
	}

	// добавляем последнее слово, если оно есть
	if word != "" {
		result[word]++
	}

	return result
}
