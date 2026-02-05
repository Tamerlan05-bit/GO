package piscine

import (
	"strings"
	"unicode"
)

func NotDecimal(dec string) string {
	if dec == "" {
		return "\n"
	}

	isValid := true
	dotCount := 0
	for i, c := range dec {
		if c == '.' {
			dotCount++
			if dotCount > 1 {
				isValid = false
				break
			}
		} else if c == '-' {
			if i != 0 {
				isValid = false
				break
			}
		} else if !unicode.IsDigit(c) {
			isValid = false
			break
		}
	}

	if !isValid {
		return dec + "\n"
	}

	if !strings.Contains(dec, ".") || strings.HasSuffix(dec, ".0") {
		return dec + "\n"
	}

	parts := strings.Split(dec, ".")
	return parts[0] + parts[1] + "\n"
}
