package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	started := false

	for _, r := range s {
		if !started && r == '-' {
			sign = -1
			continue
		}

		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
			started = true
		}
	}

	return result * sign
}
