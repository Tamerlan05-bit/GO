package piscine

func CamelToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		if runes[i] < 'A' || runes[i] > 'z' {
			return s
		}

		if i == len(runes)-1 && runes[i] >= 'A' && runes[i] <= 'Z' {
			return s
		}

		if i > 0 &&
			runes[i] >= 'A' && runes[i] <= 'Z' &&
			runes[i-1] >= 'A' && runes[i-1] <= 'Z' {
			return s
		}
	}

	result := []rune{}

	for i, r := range runes {
		if r >= 'A' && r <= 'Z' && i != 0 {
			result = append(result, '_')
		}
		result = append(result, r)
	}

	return string(result)
}
