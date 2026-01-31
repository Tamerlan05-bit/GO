package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := len(deck) / 4
	index := 0

	for player := 1; player <= 4; player++ {
		fmt.Printf("Player %d: ", player)

		for i := 0; i < cardsPerPlayer; i++ {
			fmt.Printf("%d", deck[index])
			if i < cardsPerPlayer-1 {
				fmt.Printf(", ")
			}
			index++
		}

		fmt.Printf("\n")
	}
}
