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

	// Print 'x = ' dynamically
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print the number '42' dynamically (for points.x)
	num := points.x
	if num >= 10 {
		z01.PrintRune(rune(num/10 + '0')) // Print tens digit
	}
	z01.PrintRune(rune(num%10 + '0')) // Print ones digit

	// Print ', y = ' dynamically
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print the number '21' dynamically (for points.y)
	num = points.y
	if num >= 10 {
		z01.PrintRune(rune(num/10 + '0')) // Print tens digit
	}
	z01.PrintRune(rune(num%10 + '0')) // Print ones digit

	// Print newline
	z01.PrintRune('\n')
}
