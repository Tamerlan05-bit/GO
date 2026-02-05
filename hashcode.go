package piscine

import (
	"os"
)

func HashCode(dec string) string {
	result := ""
	size := len(dec)

	for _, ch := range dec {
		hashed := (int(ch) + size) % 127
		if hashed < 33 {
			hashed += 33
		}
		result += string(rune(hashed))
	}

	return result
}
