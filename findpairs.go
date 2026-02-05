package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Invalid input.")
		return
	}

	arrStr := os.Args[1]
	targetStr := os.Args[2]

	target, err := strconv.Atoi(targetStr)
	if err != nil || strings.Contains(targetStr, " ") {
		fmt.Println("Invalid target sum.")
		return
	}

	if !strings.HasPrefix(arrStr, "[") || !strings.HasSuffix(arrStr, "]") {
		fmt.Println("Invalid input.")
		return
	}

	trimmed := strings.Trim(arrStr, "[]")
	if len(trimmed) == 0 {
		fmt.Println("No pairs found.")
		return
	}

	parts := strings.Split(trimmed, ",")
	arr := make([]int, len(parts))

	for i, p := range parts {
		p = strings.TrimSpace(p)
		num, err := strconv.Atoi(p)
		if err != nil {
			fmt.Printf("Invalid number: %s\n", p)
			return
		}
		arr[i] = num
	}

	used := make([]bool, len(arr))
	var pairs [][]int

	for i := 0; i < len(arr); i++ {
		if used[i] {
			continue
		}
		for j := i + 1; j < len(arr); j++ {
			if used[j] {
				continue
			}
			if arr[i]+arr[j] == target {
				pairs = append(pairs, []int{i, j})
				used[i] = true
				used[j] = true
				break
			}
		}
	}

	if len(pairs) == 0 {
		fmt.Println("No pairs found.")
	} else {
		fmt.Printf("Pairs with sum %d: %v\n", target, pairs)
	}
}
