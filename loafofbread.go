package piscine

func LoafOfBread(str string) string {
	result := ""
	count := 0
	totalLetters := 0

	// Count non-space characters
	for _, ch := range str {
		if ch != ' ' {
			totalLetters++
		}
	}

	if totalLetters < 5 {
		return "Invalid Output\n"
	}

	i := 0
	for i < len(str) {
		count = 0
		started := false

		// Collect 5 non-space characters
		for i < len(str) && count < 5 {
			if str[i] != ' ' {
				result += string(str[i])
				count++
				started = true
			}
			i++
		}

		if !started {
			break
		}

		// Skip the next character
		if i < len(str) {
			i++
		}

		// Add space if more characters remain
		for j := i; j < len(str); j++ {
			if str[j] != ' ' {
				result += " "
				break
			}
		}
	}

	return result
}
