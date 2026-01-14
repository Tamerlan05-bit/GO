package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		if n == -n { // случай MinInt
			// MinInt на Go равен -2147483648, делаем так:
			PrintNbr(-(n / 10))
			z01.PrintRune('8')
			return
		}
		n = -n
	}
	if n > 9 {
		PrintNbr(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}
