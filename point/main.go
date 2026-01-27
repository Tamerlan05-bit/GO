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
	p := &point{}
	setPoint(p)

	s := "x = , y = \n"
	values := []int{p.x, p.y}
	i := 0

	for _, c := range s {
		if c == ',' || c == '\n' || c == 'x' || c == 'y' || c == ' ' || c == '=' {
			z01.PrintRune(c)
		} else {
			n := values[i]
			if n >= 10 {
				z01.PrintRune('0' + rune(n/10))
			}
			z01.PrintRune('0' + rune(n%10))
			i++
		}
	}
}
