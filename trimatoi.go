package piscine

func TrimAtoi(s string) int {
	if s == "" {
		return 0
	}

	sign := 1
	result := 0
	i := 0

	// handle optional '-' only at the very beginning
	if s[0] == '-' {
		sign = -1
		i++
	}

	if i >= len(s) || s[i] < '0' || s[i] > '9' {
		// first character after optional '-' must be a digit
		return 0
	}

	for ; i < len(s); i++ {
		r := s[i]
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		} else {
			// stop parsing after digits end
			break
		}
	}

	return result * sign
}
