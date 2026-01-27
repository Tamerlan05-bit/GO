package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) < 2 || args[0] != "-c" {
		return
	}
	count := 0
	fmt.Sscanf(args[1], "%d", &count)
	files := args[2:]
	errorOccurred := false

	for i, name := range files {
		data, err := os.ReadFile(name)
		if len(files) > 1 {
			if i > 0 {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", name)
		}
		if err != nil {
			fmt.Printf("%s\n", err.Error())
			errorOccurred = true
			continue
		}
		if count > len(data) {
			count = len(data)
		}
		fmt.Printf("%s", data[len(data)-count:])
	}
	if errorOccurred {
		os.Exit(1)
	}
}
