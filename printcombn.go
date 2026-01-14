package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		z01.PrintRune('\n')
		return
	}

	digits := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	comb := make([]int, n)

	isLast := func() bool {
		start := 10 - n
		for i := 0; i < n; i++ {
			if comb[i] != start+i {
				return false
			}
		}
		return true
	}

	var backtrack func(pos int, start int)
	backtrack = func(pos int, start int) {
		if pos == n {
			for i := 0; i < n; i++ {
				z01.PrintRune(digits[comb[i]])
			}
			if !isLast() {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			return
		}

		for d := start; d <= 10-(n-pos); d++ {
			comb[pos] = d
			backtrack(pos+1, d+1)
		}
	}

	backtrack(0, 0)
	z01.PrintRune('\n')
}
