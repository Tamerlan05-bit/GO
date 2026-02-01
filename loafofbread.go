package piscine

func LoafOfBread(str string) string {
	// Step 1: Remove all spaces to work with a continuous stream of characters
	var cleaned []rune
	for _, r := range str {
		if r != ' ' {
			cleaned = append(cleaned, r)
		}
	}

	// Step 2: Validate length
	if len(cleaned) < 5 {
		return "Invalid Output\n"
	}

	var result []rune
	i := 0
	for i < len(cleaned) {
		// Take up to 5 characters
		for j := 0; j < 5 && i < len(cleaned); j++ {
			result = append(result, cleaned[i])
			i++
		}

		// Skip the next character (the "break" in the loaf)
		i++

		// If there are still characters left, add a space before the next 5
		if i < len(cleaned) {
			result = append(result, ' ')
		}
	}

	// Step 3: Add the required newline
	return string(result) + "\n"
}
