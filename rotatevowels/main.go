package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func mirrorVowels(s string) string {
	runes := []rune(s)
	vowels := []rune{}

	// Collect all vowels
	for _, r := range runes {
		if isVowel(r) {
			vowels = append(vowels, r)
		}
	}

	// Replace vowels in reverse order
	j := len(vowels) - 1
	for i := 0; i < len(runes); i++ {
		if isVowel(runes[i]) {
			runes[i] = vowels[j]
			j--
		}
	}

	return string(runes)
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		z01.PrintRune('\n')
		return
	}

	// Step 1: concatenate all arguments with spaces
	all := ""
	for i, arg := range args {
		all += arg
		if i != len(args)-1 {
			all += " "
		}
	}

	// Step 2: mirror vowels in the full string
	result := mirrorVowels(all)

	// Step 3: print
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
