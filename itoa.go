package piscine

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	result := ""
	for n > 0 {
		result = string('0'+n%10) + result
		n /= 10
	}

	return sign + result
}
