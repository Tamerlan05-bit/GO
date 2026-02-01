package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListSize(l *List) int {
	count := 0
	current := l.Head

	// Traverse the list until the end
	for current != nil {
		count++
		current = current.Next
	}

	return count
}
