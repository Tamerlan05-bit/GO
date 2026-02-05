package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error")
		return
	}

	expression := os.Args[1]
	tokens := strings.Fields(expression)
	stack := []int{}

	for _, token := range tokens {
		switch token {
		case "+", "-", "*", "/", "%":
			if len(stack) < 2 {
				fmt.Println("Error")
				return
			}
			b := stack[len(stack)-1]
			a := stack[len(stack)-2]
			stack = stack[:len(stack)-2]

			var res int
			switch token {
			case "+":
				res = a + b
			case "-":
				res = a - b
			case "*":
				res = a * b
			case "/":
				if b == 0 {
					fmt.Println("Error")
					return
				}
				res = a / b
			case "%":
				if b == 0 {
					fmt.Println("Error")
					return
				}
				res = a % b
			}

			stack = append(stack, res)

		default:
			num, err := strconv.Atoi(token)
			if err != nil {
				fmt.Println("Error")
				return
			}
			stack = append(stack, num)
		}
	}

	if len(stack) != 1 {
		fmt.Println("Error")
		return
	}

	fmt.Println(stack[0])
}
