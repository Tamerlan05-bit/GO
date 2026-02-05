package piscine

import (
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n <= 1 {
		return
	}

	first := true
	for i := 2; i*i <= n; i++ {
		for n%i == 0 {
			if !first {
				os.Stdout.Write([]byte("*"))
			}
			os.Stdout.Write([]byte(Itoa(i)))
			n /= i
			first = false
		}
	}

	if n > 1 {
		if !first {
			os.Stdout.Write([]byte("*"))
		}
		os.Stdout.Write([]byte(Itoa(n)))
	}
	os.Stdout.Write([]byte("\n"))
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	str := ""
	if n < 0 {
		str = "-"
		n = -n
	}

	digits := ""
	for n > 0 {
		digits = string('0'+n%10) + digits
		n /= 10
	}
	return str + digits
}
