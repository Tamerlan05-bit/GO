package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 4 {
		return
	}

	if args[1] != "-c" {
		return
	}

	reqBytes := StrConv(args[2])
	exitStatus := 0
	printHeaders := len(args) > 4

	for i := 3; i < len(args); i++ {
		filename := args[i]
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			exitStatus = 1
			continue
		}

		fileInfo, err := os.Stat(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			exitStatus = 1
			file.Close()
			continue
		}

		if printHeaders {
			if i > 3 {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", filename)
		}

		fileSize := fileInfo.Size()
		var offset int64
		if int64(reqBytes) > fileSize {
			offset = 0
		} else {
			offset = fileSize - int64(reqBytes)
		}

		_, err = file.Seek(offset, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			exitStatus = 1
			file.Close()
			continue
		}

		bytesToRead := fileSize - offset
		buf := make([]byte, bytesToRead)
		n, err := file.Read(buf)
		if err != nil && fileSize != 0 {
			if n == 0 {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				exitStatus = 1
			}
		}

		fmt.Printf("%s", string(buf[:n]))
		file.Close()
	}

	if exitStatus != 0 {
		os.Exit(1)
	}
}

// StrConv converts a string of digits to int
func StrConv(s string) int {
	runes := []rune(s)
	res := 0
	for _, ch := range runes {
		res = res*10 + int(ch-'0')
	}
	return res
}
