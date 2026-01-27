package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	// Printing the string with calculated digits
	printString := "x = , y = \n"
	digits := []int{points.x, points.y}
	digitIndex := 0

	for _, char := range printString {
		if char == ',' || char == '\n' || char == ' ' || char == '=' || char == 'x' || char == 'y' {
			z01.PrintRune(char)
		} else {
			// Extract digits for the number
			num := digits[digitIndex]
			if num >= 10 {
				z01.PrintRune(rune(num/10 + '0'))  // Print tens digit
			}
			z01.PrintRune(rune(num%10 + '0'))  // Print ones digit
			digitIndex++
		}
	}
}
