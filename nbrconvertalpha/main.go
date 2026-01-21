package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isNumber(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
	upper := false

	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	// 🚨 If no arguments, print nothing
	if len(args) == 0 {
		return
	}

	for _, arg := range args {
		n := isNumber(arg)

		if n < 1 || n > 26 {
			z01.PrintRune(' ')
			continue
		}

		if upper {
			z01.PrintRune(rune('A' + n - 1))
		} else {
			z01.PrintRune(rune('a' + n - 1))
		}
	}

	z01.PrintRune('\n')
}
