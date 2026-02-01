package piscine

func LoafOfBread(str string) string {
	// 1. Clean the string of existing spaces
	var cleaned []rune
	for _, r := range str {
		if r != ' ' {
			cleaned = append(cleaned, r)
		}
	}

	// 2. Validate length
	if len(cleaned) < 5 {
		return "Invalid Output\n"
	}

	var result []rune
	for i := 0; i < len(cleaned); i++ {
		// Every 6th character (index 5, 11, 17...) is skipped and replaced by a space
		if (i+1)%6 == 0 {
			result = append(result, ' ')
		} else {
			result = append(result, cleaned[i])
		}
	}

	// 3. Clean up trailing spaces and add newline
	resStr := string(result)
	for len(resStr) > 0 && resStr[len(resStr)-1] == ' ' {
		resStr = resStr[:len(resStr)-1]
	}

	return resStr + "\n"
}
