package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}
	comb := make([]int, n)
	for i := 0; i < n; i++ {
		comb[i] = i
	}

	for {
		// Печатаем текущую комбинацию
		for i := 0; i < n; i++ {
			z01.PrintRune(rune(comb[i] + '0'))
		}

		// Проверяем, нужно ли ставить запятую и пробел
		if comb[0] != 10-n {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}

		// Генерация следующей комбинации
		i := n - 1
		for i >= 0 && comb[i] == 10-n+i {
			i--
		}
		if i < 0 {
			break
		}
		comb[i]++
		for j := i + 1; j < n; j++ {
			comb[j] = comb[j-1] + 1
		}
	}
	backtrack(0, 0)
	z01.PrintRune('\n')
}
