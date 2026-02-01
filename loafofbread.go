package piscine

func LoafOfBread(str string) string {
	result := ""
	letterCount := 0

	// Count non-space characters
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			letterCount++
		}
	}

	if letterCount < 5 {
		return "Invalid Output"
	}

	i := 0
	for i < len(str) {
		count := 0
		start := len(result)

		// Collect 5 non-space characters
		for i < len(str) && count < 5 {
			if str[i] != ' ' {
				result += string(str[i])
				count++
			}
			i++
		}

		// If no characters were added, stop
		if start == len(result) {
			break
		}

		// Skip the next character
		if i < len(str) {
			i++
		}

		// Add space if more letters exist
		for j := i; j < len(str); j++ {
			if str[j] != ' ' {
				result += " "
				break
			}
		}
	}

	return result
}
