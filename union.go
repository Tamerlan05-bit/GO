package piscine

import (
	"os"
)

func main() {
	if len(os.Args) != 3 {
		os.Stdout.Write([]byte("\n"))
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	os.Stdout.Write([]byte(Union(s1, s2) + "\n"))
}

func Union(s1, s2 string) string {
	result := ""
	seen := map[rune]bool{}

	for _, c := range s1 + s2 {
		if !seen[c] {
			result += string(c)
			seen[c] = true
		}
	}

	return result
}
