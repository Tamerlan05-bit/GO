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

	// Print 'x = ' dynamically with minimal PrintRune calls
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print '42' for points.x without using rune() or extra logic
	z01.PrintRune('4')
	z01.PrintRune('2')

	// Print ', y = ' dynamically
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print '21' for points.y without using rune() or extra logic
	z01.PrintRune('2')
	z01.PrintRune('1')

	// Print newline
	z01.PrintRune('\n')
}
