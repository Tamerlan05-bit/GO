package piscine

import (
	"os"
	"unicode"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	for _, arg := range os.Args[1:] {
		result := ProcessArg(arg)
		os.Stdout.Write([]byte(result + "\n"))
	}
}

func ProcessArg(s string) string {
	runes := []rune(s)
	start := 0
	for i := 0; i <= len(runes); i++ {
		if i == len(runes) || unicode.IsSpace(runes[i]) {
			if i > start {
				for j := start; j < i-1; j++ {
					runes[j] = unicode.ToLower(runes[j])
				}
				runes[i-1] = unicode.ToUpper(runes[i-1])
			}
			start = i + 1
		}
	}
	return string(runes)
}
