package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			// Первая цифра i
			z01.PrintRune('0' + i/10)
			// Вторая цифра i
			z01.PrintRune('0' + i%10)
			z01.PrintRune(' ')
			// Первая цифра j
			z01.PrintRune('0' + j/10)
			// Вторая цифра j
			z01.PrintRune('0' + j%10)

			if i != 98 || j != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
}
package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			z01.PrintRune('0' + i/10) // преобразование int -> rune разрешено так
			z01.PrintRune('0' + i%10)
			z01.PrintRune(' ')
			z01.PrintRune('0' + j/10)
			z01.PrintRune('0' + j%10)
			if i != 98 || j != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
}
