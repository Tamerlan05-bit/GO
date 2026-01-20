package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	started := false

	for i, r := range s {
		if !started && r == '-' && i == 0 {
			sign = -1
			started = true
			continue
		}

		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
			started = true
		}
	}

	return result * sign
}
