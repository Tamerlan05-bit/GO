package piscine

func TrimAtoi(s string) int {
	if s == "" {
		return 0
	}

	sign := 1
	result := 0
	started := false

	for i, r := range s {
		if i == 0 && r == '-' { // sign only allowed at the very beginning
			sign = -1
			started = true
			continue
		}
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
			started = true
		} else {
			// first character is not digit or '-', invalid
			if !started {
				return 0
			}
			// stop parsing after digits end
			break
		}
	}

	return result * sign
}
