package piscine

import "github.com/01-edu/z01"

// helper function to check if base is valid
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

// recursive function to print number in base
func printNbrRec(n int, base string) {
	baseLen := len(base)
	if n >= baseLen {
		printNbrRec(n/baseLen, base)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	printNbrRec(nbr, base)
}
