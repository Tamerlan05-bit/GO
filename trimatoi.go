package piscine

func TrimAtoi(s string) int {
	if s == "" {
		return 0
	}

	sign := 1
	result := 0
	started := false

	for i, r := range s {
		if !started {
			if r == '-' && i == 0 {
				sign = -1
				started = true
				continue
			} else if r >= '0' && r <= '9' {
				result = int(r - '0')
				started = true
			} else {
				// invalid character before any digits → return 0
				return 0
			}
		} else {
			// parsing digits after starting
			if r >= '0' && r <= '9' {
				result = result*10 + int(r-'0')
			} else {
				// stop parsing after digits
				break
			}
		}
	}

	return result * sign
}
