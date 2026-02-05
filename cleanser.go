package piscine

import "os"

func main() {
	if len(os.Args) != 2 {
		os.Stdout.Write([]byte("\n"))
		return
	}

	s := os.Args[1]
	inWord := false
	firstWord := true

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c == ' ' || c == '\t' {
			inWord = false
		} else {
			if !inWord {
				if !firstWord {
					os.Stdout.Write([]byte(" "))
				}
				firstWord = false
				inWord = true
			}
			os.Stdout.Write([]byte{c})
		}
	}

	os.Stdout.Write([]byte("\n"))
}
