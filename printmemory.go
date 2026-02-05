package piscine

import "os"

func PrintMemory(arr [10]byte) {
	for i := 0; i < 10; i++ {
		if i > 0 && i%4 == 0 {
			os.Stdout.Write([]byte("\n"))
		}
		writeHex(arr[i])
		if i%4 != 3 && i != 9 {
			os.Stdout.Write([]byte(" "))
		}
	}

	os.Stdout.Write([]byte("\n"))

	for i := 0; i < 10; i++ {
		if arr[i] >= 32 && arr[i] <= 126 {
			os.Stdout.Write([]byte{arr[i]})
		} else {
			os.Stdout.Write([]byte("."))
		}
	}

	os.Stdout.Write([]byte("\n"))
}

func writeHex(b byte) {
	hex := "0123456789abcdef"
	os.Stdout.Write([]byte{
		hex[b>>4],
		hex[b&0x0f],
	})
}
