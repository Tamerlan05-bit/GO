package piscine

func ZipString(s string) string {
	if s == "" {
		return ""
	}

	result := ""
	count := 1
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i] == s[i+1] {
			count++
		} else {
			result += Itoa(count) + string(s[i])
			count = 1
		}
	}

	return result
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	str := ""
	for n > 0 {
		str = string('0'+n%10) + str
		n /= 10
	}
	return sign + str
}
