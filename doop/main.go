package main

import "os"

func printInt(n int64) {
	if n == 0 {
		os.Stdout.Write([]byte{'0', '\n'})
		return
	}
	if n < 0 {
		os.Stdout.Write([]byte{'-'})
		n = -n
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	os.Stdout.Write(digits[i:])
	os.Stdout.Write([]byte{'\n'})
}

func parseInt(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	var neg bool
	i := 0
	if s[0] == '-' {
		neg = true
		i++
	}
	var n int64
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	if neg {
		n = -n
	}
	return n, true
}

func main() {
	if len(os.Args) != 4 {
		return
	}
	a, ok1 := parseInt(os.Args[1])
	b, ok2 := parseInt(os.Args[3])
	if !ok1 || !ok2 {
		return
	}
	op := os.Args[2]

	switch op {
	case "+":
		res := a + b
		if (b > 0 && res < a) || (b < 0 && res > a) {
			return
		}
		printInt(res)
	case "-":
		res := a - b
		if (b < 0 && res < a) || (b > 0 && res > a) {
			return
		}
		printInt(res)
	case "*":
		res := a * b
		if a != 0 && res/a != b {
			return
		}
		printInt(res)
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		printInt(a / b)
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		printInt(a % b)
	}
}
