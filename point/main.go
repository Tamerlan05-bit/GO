package main

import {
	"github.com/01-edu/z01"
}

type Point struct {
	x int
	y int
}

func setPoint(ptr *Point) {
	ptr.x = 42
	ptr.y = 21
}

func printN(n int) {
	Numbers := []rune{48, 49, 50, 51, 52, 53, 54, 55, 56, 57}
	if n >= 10{
		printN(n / 10)
	}
	z01.PrintRunes(Numbers[n%10])
}

func printRunes(runes []rune) {
	for _, r:= range runes {
		z01.PrintRune(r)
	}
}

func main() {
	points := &Point{}
	setPoint (points)
	printRunes([]rune{'x', ' ', '=', ' '})
	printN(points.x)
	printRunes([]rune{',', ' ', 'y', ' ', '=', ' '})
	printN(points y)
	z01.PrintRune('\n')
}
