package piscine

import (
	"os"
	"strconv"
)

func FPrime(n int) {
	if n <= 1 {
		return
	}
	div := 2
	first := true
	for n > 1 {
		for n%div == 0 {
			if !first {
				os.Stdout.Write([]byte("*"))
			}
			os.Stdout.Write([]byte(strconv.Itoa(div)))
			n /= div
			first = false
		}
		div++
	}
	os.Stdout.Write([]byte("\n"))
}
