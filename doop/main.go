package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr, op, bStr := os.Args[1], os.Args[2], os.Args[3]
	a, err1 := strconv.ParseInt(aStr, 10, 64)
	b, err2 := strconv.ParseInt(bStr, 10, 64)
	if err1 != nil || err2 != nil {
		return
	}

	switch op {
	case "+":
		res := a + b
		if (b > 0 && res < a) || (b < 0 && res > a) {
			return
		}
		fmt.Println(res)
	case "-":
		res := a - b
		if (b < 0 && res < a) || (b > 0 && res > a) {
			return
		}
		fmt.Println(res)
	case "*":
		res := a * b
		if a != 0 && res/a != b {
			return
		}
		fmt.Println(res)
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	default:
		return
	}
}
