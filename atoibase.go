package piscine

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}

func indexInBase(r rune, base string) int {
	for i, b := range base {
		if r == b {
			return i
		}
	}
	return -1
}

func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	result := 0
	baseLen := len(base)

	for _, r := range s {
		pos := indexInBase(r, base)
		if pos == -1 {
			// invalid character in s → return 0
			return 0
		}
		result = result*baseLen + pos
	}

	return result
}
