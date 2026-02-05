package piscine

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println()
		return
	}

	input := strings.TrimSpace(os.Args[1])
	if input == "" {
		fmt.Println()
		return
	}

	words := strings.Fields(input)
	if len(words) == 0 {
		fmt.Println()
		return
	}

	if len(words) == 1 {
		fmt.Println(words[0])
		return
	}

	rotated := append(words[1:], words[0])
	fmt.Println(strings.Join(rotated, " "))
}
