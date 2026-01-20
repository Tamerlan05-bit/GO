package piscine

import "github.com/01-edu/z01"

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}

func printNbrRec(n int, base string) {
	baseLen := len(base)
	var digit int

	if n < 0 {
		digit = -(n % baseLen)
		if n/baseLen != 0 {
			printNbrRec(n/baseLen, base)
		}
	} else {
		digit = n % baseLen
		if n/baseLen != 0 {
			printNbrRec(n/baseLen, base)
		}
	}

	z01.PrintRune(rune(base[digit]))
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
	}

	printNbrRec(nbr, base)
}
