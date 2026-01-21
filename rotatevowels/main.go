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

	// collect vowels
	for _, r := range runes {
		if isVowel(r) {
			vowels = append(vowels, r)
		}
	}

	// replace vowels in reverse order
	j := len(vowels) - 1
	for i := 0; i < len(runes); i++ {
		if isVowel(runes[i]) {
			runes[i] = vowels[j]
			j--
		}
	}

	return string(runes)
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		z01.PrintRune('\n')
		return
	}

	for i, arg := range args {
		result := mirrorVowels(arg)
		printStr(result)

		if i != len(args)-1 {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}
