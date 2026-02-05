package piscine

import (
	"fmt"
	"os"
	"strings"
)

func isVowel(c byte) bool {
	c = byte(strings.ToLower(string(c))[0])
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'
}

func main() {
	if len(os.Args) != 2 {
		return
	}

	word := os.Args[1]
	n := len(word)
	firstVowelIndex := -1

	for i := 0; i < n; i++ {
		if isVowel(word[i]) {
			firstVowelIndex = i
			break
		}
	}

	if firstVowelIndex == -1 {
		fmt.Println("No vowels")
		return
	}

	if firstVowelIndex == 0 {
		fmt.Println(word + "ay")
	} else {
		fmt.Println(word[firstVowelIndex:] + word[:firstVowelIndex] + "ay")
	}
}
