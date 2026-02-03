package piscine

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	str := os.Args[1]
	old := os.Args[2]
	new := os.Args[3]

	if len(old) != 1 || len(new) != 1 {
		fmt.Println(str)
		return
	}

	found := false
	result := []rune{}

	for _, r := range str {
		if r == rune(old[0]) {
			result = append(result, rune(new[0]))
			found = true
		} else {
			result = append(result, r)
		}
	}

	if !found {
		fmt.Println(str)
	} else {
		fmt.Println(string(result))
	}
}
