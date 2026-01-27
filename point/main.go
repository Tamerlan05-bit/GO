    package main

import "github.com/01-edu/z01"

type Point struct {
	x int
	y int
}

func setPoint(ptr *Point) {
	ptr.x = 42
	ptr.y = 21
}

func printN(n int) {
	numbers := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	if n >= 10 {
		printN(n / 10)
	}
	z01.PrintRune(numbers[n%10])
}

func printRunes(runes []rune) {
	for _, r := range runes {
		z01.PrintRune(r)
	}
}

func main() {
	points := &Point{}
	setPoint(points)

	printRunes([]rune{'x', ' ', '=', ' '})
	printN(points.x)
	printRunes([]rune{',', ' ', 'y', ' ', '=', ' '})
	printN(points.y)
	z01.PrintRune('\n')
}
