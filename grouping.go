package piscine

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	pattern := os.Args[1]
	text := os.Args[2]

	if pattern == "" || text == "" {
		return
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return
	}

	words := strings.Fields(text)
	count := 1

	for _, word := range words {
		matches := re.FindAllStringSubmatch(word, -1)
		if matches != nil {
			for range matches {
				fmt.Printf("%d: %s\n", count, word)
				count++
			}
		}
	}
}
