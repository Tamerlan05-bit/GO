package piscine

import "unicode"

func FifthAndSkip(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	runes := []rune{}
	for _, c := range str {
		if !unicode.IsSpace(c) {
			runes = append(runes, c)
		}
	}

	if len(runes) < 5 {
		return "Invalid Input\n"
	}

	result := []rune{}
	for i := 0; i < len(runes); {
		end := i + 5
		if end > len(runes) {
			end = len(runes)
		}
		result = append(result, runes[i:end]...)
		i = end

		if i < len(runes) {
			result = append(result, ' ')
		}
		i++
	}

	return string(result)
}
