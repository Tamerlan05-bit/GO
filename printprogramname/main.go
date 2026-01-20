package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]

	// find last '/' to get only the program name
	lastSlash := -1
	for i, r := range name {
		if r == '/' {
			lastSlash = i
		}
	}

	// slice after last '/'
	progName := name
	if lastSlash != -1 {
		progName = name[lastSlash+1:]
	}

	// print character by character
	for _, r := range progName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
