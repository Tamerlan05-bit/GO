package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) < 3 || args[0] != "-c" {
		return
	}

	n := 0
	fmt.Sscanf(args[1], "%d", &n)
	files := args[2:]
	hasError := false
	printed := false

	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			fmt.Printf("%s\n", err.Error())
			hasError = true
			continue
		}

		if len(files) > 1 {
			if printed {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", name)
			printed = true
		}

		if n > len(data) {
			n = len(data)
		}
		fmt.Printf("%s", data[len(data)-n:])
	}

	if hasError {
		os.Exit(1)
	}
}
