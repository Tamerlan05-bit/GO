package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Loop through all arguments except the program name
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		// Print each character of the argument
		for _, r := range arg {
			z01.PrintRune(r)
		}
		// Print newline after each argument
		z01.PrintRune('\n')
	}
}
