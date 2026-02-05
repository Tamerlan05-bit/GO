package piscine

import "os"

func main() {
	first := true

	for a := 9; a >= 0; a-- {
		for b := a - 1; b >= 0; b-- {
			for c := b - 1; c >= 0; c-- {
				if !first {
					os.Stdout.Write([]byte(", "))
				}
				first = false

				os.Stdout.Write([]byte{
					byte(a + '0'),
					byte(b + '0'),
					byte(c + '0'),
				})
			}
		}
	}

	os.Stdout.Write([]byte("\n"))
}
