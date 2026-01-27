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
	s := "x = 42, y = 21\n"
	for _, c := range s {
		z01.PrintRune(c)
	}
}
