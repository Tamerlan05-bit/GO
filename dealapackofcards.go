package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := len(deck) / players
	index := 0

	for i := 1; i <= players; i++ {
		for _, r := range []rune("Player ") {
			z01.PrintRune(r)
		}
		z01.PrintRune(rune(i + '0'))
		z01.PrintRune(':')
		z01.PrintRune(' ')

		for j := 0; j < cardsPerPlayer; j++ {
			num := deck[index]
			if num >= 10 {
				z01.PrintRune(rune(num/10 + '0'))
			}
			z01.PrintRune(rune(num%10 + '0'))

			if j < cardsPerPlayer-1 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			index++
		}

		z01.PrintRune('\n')
	}
}
