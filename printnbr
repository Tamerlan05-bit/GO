package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		if n == -2147483648 { // минимальный int
			// разложим на 2 шага, чтобы не выйти за пределы int
			z01.PrintRune('2')
			PrintNbr(147483648)
			return
		}
		n = -n
	}
	if n >= 10 {
		PrintNbr(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}

