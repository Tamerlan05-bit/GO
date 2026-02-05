package piscine

import (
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
				// Формируем строку вручную
				line := itoa(count) + ": " + word + "\n"
				os.WriteString(os.Stdout, line)
				count++
			}
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}

	var b [20]byte
	i := len(b)

	for n > 0 {
		i--
		b[i] = byte(n%10) + '0'
		n /= 10
	}

	if neg {
		i--
		b[i] = '-'
	}

	return string(b[i:])
}
