package main

import (
	"os"
)

func Chunk(slice []int, size int) {
	if size == 0 {
		os.Stdout.Write([]byte("\n"))
		return
	}

	if len(slice) == 0 {
		os.Stdout.Write([]byte("[]\n"))
		return
	}

	os.Stdout.Write([]byte("["))
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}

		os.Stdout.Write([]byte("["))
		for j := i; j < end; j++ {
			os.Stdout.Write([]byte(Itoa(slice[j])))
			if j != end-1 {
				os.Stdout.Write([]byte(" "))
			}
		}
		os.Stdout.Write([]byte("]"))

		if end != len(slice) {
			os.Stdout.Write([]byte(" "))
		}
	}
	os.Stdout.Write([]byte("]\n"))
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	str := ""
	if n < 0 {
		str = "-"
		n = -n
	}
	digits := ""
	for n > 0 {
		digits = string('0'+n%10) + digits
		n /= 10
	}
	return str + digits
}
