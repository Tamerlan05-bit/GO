package piscine

import (
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		os.Stdout.Write([]byte("0\n"))
		return
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n <= 0 {
		os.Stdout.Write([]byte("0\n"))
		return
	}

	sum := 0
	for i := 2; i <= n; i++ {
		if isPrime(i) {
			sum += i
		}
	}

	os.Stdout.Write([]byte(Itoa(sum) + "\n"))
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	str := ""
	for n > 0 {
		str = string('0'+n%10) + str
		n /= 10
	}
	return str
}
