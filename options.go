package piscine

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
		return
	}

	var options int32 = 0
	for _, arg := range os.Args[1:] {
		if arg == "-h" || arg == "--help" {
			fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
			return
		}
		if len(arg) < 2 || arg[0] != '-' {
			fmt.Println("Invalid Option")
			return
		}
		for _, c := range arg[1:] {
			if c < 'a' || c > 'z' {
				fmt.Println("Invalid Option")
				return
			}
			options |= 1 << (c - 'a')
		}
	}

	for i := 3; i >= 0; i-- {
		byteVal := (options >> (i * 8)) & 0xFF
		fmt.Printf("%08b", byteVal)
		if i != 0 {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}
