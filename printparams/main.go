package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Loop through all arguments except the program name
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		// Print the argument character by character
		for _, r := range arg {
			z01.PrintRune(r)
		}
		// Print a space if it's not the last argument
		if i != len(os.Args)-1 {
			z01.PrintRune(' ')
		}
	}
	// Print newline at the end
	z01.PrintRune('\n')
}
