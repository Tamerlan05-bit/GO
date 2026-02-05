package piscine

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR: cannot convert to roman digit")
		return
	}

	num, err := strconv.Atoi(os.Args[1])
	if err != nil || num <= 0 || num >= 4000 {
		fmt.Println("ERROR: cannot convert to roman digit")
		return
	}

	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "(M-C)", "D", "(C-D)", "C", "(C-X)", "L", "(X-L)", "X", "(X-I)", "V", "(I-V)", "I"}

	calc := ""
	temp := num

	for i := 0; i < len(values); i++ {
		for temp >= values[i] {
			if calc != "" {
				calc += "+"
			}
			calc += symbols[i]
			temp -= values[i]
		}
	}

	fmt.Println(calc)
	fmt.Println(roman(num))
}

func roman(num int) string {
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

	res := ""
	for i := 0; i < len(values); i++ {
		for num >= values[i] {
			res += symbols[i]
			num -= values[i]
		}
	}
	return res
}
