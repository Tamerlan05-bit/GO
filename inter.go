package piscine

import (
	"os"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	os.Stdout.Write([]byte(Inter(s1, s2) + "\n"))
}


func Inter(s1, s2 string) string {
	result := ""
	seen := map[rune]bool{}

	for _, c := range s1 {
		if !seen[c] && Contains(s2, c) {
			result += string(c)
			seen[c] = true
		}
	}

	return result
}

func Contains(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}
