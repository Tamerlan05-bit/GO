package piscine

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	code := os.Args[1]
	cells := [2048]byte{}
	ptr := 0
	stack := []int{}

	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '>':
			ptr++
			if ptr >= len(cells) {
				ptr = 0
			}
		case '<':
			ptr--
			if ptr < 0 {
				ptr = len(cells) - 1
			}
		case '+':
			cells[ptr]++
		case '-':
			cells[ptr]--
		case '.':
			fmt.Printf("%c", cells[ptr])
		case '[':
			if cells[ptr] == 0 {
				loop := 1
				for loop > 0 {
					i++
					if i >= len(code) {
						break
					}
					if code[i] == '[' {
						loop++
					} else if code[i] == ']' {
						loop--
					}
				}
			} else {
				stack = append(stack, i)
			}
		case ']':
			if cells[ptr] != 0 {
				if len(stack) == 0 {
					fmt.Println("Error: unmatched ']'")
					return
				}
				i = stack[len(stack)-1]
			} else {
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}
}
