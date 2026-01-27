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

func printNumber(num int) {
	// Print tens place if >= 10
	if num >= 10 {
		z01.PrintRune(rune(num/10 + '0')) // Print tens digit
	}
	// Print ones place
	z01.PrintRune(rune(num%10 + '0')) // Print ones digit
}

func main() {
	points := &point{}
	setPoint(points)

	// Print 'x = ' dynamically
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print points.x dynamically (42)
	printNumber(points.x)

	// Print ', y = ' dynamically
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print points.y dynamically (21)
	printNumber(points.y)

	// Print newline
	z01.PrintRune('\n')
}
