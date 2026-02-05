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

	if HiddenP(s1, s2) {
		os.Stdout.Write([]byte("1\n"))
	} else {
		os.Stdout.Write([]byte("0\n"))
	}
}

func HiddenP(s1, s2 string) bool {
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
