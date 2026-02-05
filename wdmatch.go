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

	if WdMatch(s1, s2) {
		os.Stdout.Write([]byte(s1 + "\n"))
	}
}

func WdMatch(s1, s2 string) bool {
	if len(s1) == 0 {
		return true
	}

	i, j := 0, 0
	for i < len(s1) && j < len(s2) {
		if s1[i] == s2[j] {
			i++
		}
		j++
	}

	return i == len(s1)
}
