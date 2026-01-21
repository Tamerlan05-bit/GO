package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printHelp() {
	printStr("--insert\n")
	printStr("  -i\n")
	printStr("\t This flag inserts the string into the string passed as argument.\n")
	printStr("--order\n")
	printStr("  -o\n")
	printStr("\t This flag will behave like a boolean, if it is called it will order the argument.\n")
}

func sortASCII(s string) string {
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		for j := i + 1; j < len(r); j++ {
			if r[i] > r[j] {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	return string(r)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	insert := ""
	order := false
	str := ""

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		} else if len(arg) >= 9 && arg[:9] == "--insert=" {
			insert = arg[9:]
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insert = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			str = arg
		}
	}

	if insert != "" {
		str += insert
	}

	if order {
		str = sortASCII(str)
	}

	printStr(str)
	z01.PrintRune('\n')
}
