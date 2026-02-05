package piscine

func IsCapitalized(s string) bool {
	if s == "" {
		return false
	}

	hasWord := false
	startOfWord := true

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c == ' ' || c == '\t' {
			startOfWord = true
		} else {
			if startOfWord {
				hasWord = true
				if c >= 'a' && c <= 'z' {
					return false
				}
				startOfWord = false
			}
		}
	}

	return hasWord
}
