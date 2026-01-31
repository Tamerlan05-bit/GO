package piscine

import "github.com/01-edu/z01"

func printStr(s string) {
	for i := 0; i <  len(s); i++ {
		z01.PrintRune(s[i])
	}
}

func printNumber(n int) {
	if n >= 10 {
		printNumber(n / 10)
	}
	z01.PrintRune(n%10 + '0')
}

func DealAPackOfCards(deck []int) {
	i := 0

	for player := 1; player <= 4; player++ {
		printStr("Player ")
		z01.PrintRune(player + '0')
		printStr(": ")

		card := 0
		for card < 13 {
			printNumber(deck[i])

			if card < 12 {
				printStr(", ")
			}

			i++
			card++
		}

		z01.PrintRune('\n')
	}
}
