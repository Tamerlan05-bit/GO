package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	foundDigit := false

	for i, r := range s {
		if !foundDigit {
			if r == '-' && i == 0 {
				sign = -1
			} else if r >= '0' && r <= '9' {
				result = int(r - '0')
				foundDigit = true
			}
			// ignore all other characters before first digit
		} else {
			if r >= '0' && r <= '9' {
				result = result*10 + int(r-'0')
			} else {
				// stop parsing after digits
				break
			}
		}
	}

	if !foundDigit {
		return 0
	}
	return result * sign
}
