package main

import "github.com/01-edu/z01"

type Door struct {
	state int
}

const (
	CLOSE = 0
	OPEN  = 1
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func PrintLn() {
	z01.PrintRune('\n')
}

func OpenDoor(ptrDoor *Door) bool {
	PrintStr("Door Opening...")
	PrintLn()
	ptrDoor.state = OPEN
	return true
}

func CloseDoor(ptrDoor *Door) bool {
	PrintStr("Door Closing...")
	PrintLn()
	ptrDoor.state = CLOSE
	return true
}

func IsDoorOpen(ptrDoor *Door) bool {
	z01.PrintRune('i')
	z01.PrintRune('s')
	PrintStr(" the Door opened ?")
	PrintLn()
	return ptrDoor.state == OPEN
}

func IsDoorClose(ptrDoor *Door) bool {
	z01.PrintRune('i')
	z01.PrintRune('s')
	PrintStr(" the Door closed ?")
	PrintLn()
	return ptrDoor.state == CLOSE
}

func main() {
	door := &Door{}

	OpenDoor(door)
	if IsDoorClose(door) {
		OpenDoor(door)
	}
	if IsDoorOpen(door) {
		CloseDoor(door)
	}
	if door.state == OPEN {
		CloseDoor(door)
	}
}
