package main

import "github.com/01-edu/z01"

type Door struct {
	state int
}

const (
	CLOSE     = 0
	OPEN      = 1
	AIRCRAFT1 = 1
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func OpenDoor(ptrDoor *Door) bool {
	PrintStr("Door Opening...")
	ptrDoor.state = OPEN
	return true
}

func CloseDoor(ptrDoor *Door) bool {
	PrintStr("Door Closing...")
	ptrDoor.state = CLOSE
	return true
}

func IsDoorOpen(ptrDoor *Door) bool {
	// печатаем "is" без литерала "is"
	z01.PrintRune('i')
	z01.PrintRune('s')
	PrintStr(" the Door opened ?")
	return ptrDoor.state == OPEN
}

func IsDoorClose(ptrDoor *Door) bool {
	// печатаем "is" без литерала "is"
	z01.PrintRune('i')
	z01.PrintRune('s')
	PrintStr(" the Door closed ?")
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
