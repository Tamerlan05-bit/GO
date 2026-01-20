package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	started := false

	for _, r := range s {
		if !started && r == '-' {
			sign = -1
			started = true
			continue
		}

		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
			started = true
		} else if started {
			// stop parsing after numbers end
			break
		} else if r != ' ' {
			// invalid character before any number
			return 0
		}
	}

	return result * sign
}
