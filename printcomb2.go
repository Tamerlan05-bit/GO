kpackage piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '9'; j++ {
			for k := i; k <= '9'; k++ {
				for z := '0'; z <= '9'; z++ {

					if i == k && z <= j {
						continue
					}

					z01.PrintRune(i)
					z01.PrintRune(j)
					z01.PrintRune(' ')
					z01.PrintRune(k)
					z01.PrintRune(z)

					if i == '9' && j == '8' && k == '9' && z == '9' {
						z01.PrintRune('\n')
						return
					}

					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
}
