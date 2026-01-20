package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	newWord := true

	for i, r := range runes {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if newWord && r >= 'a' && r <= 'z' {
				// capitalize first letter of word
				runes[i] = r - ('a' - 'A')
			} else if !newWord && r >= 'A' && r <= 'Z' {
				// lowercase the rest
				runes[i] = r + ('a' - 'A')
			}
			newWord = false
		} else {
			// non-alphanumeric character → next character starts a new word
			newWord = true
		}
	}

	return string(runes)
}
