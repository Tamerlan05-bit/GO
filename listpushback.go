package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	// 1. Create the new node
	newNode := &NodeL{Data: data}

	// 2. Check if the list is empty
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
		return
	}

	// 3. If not empty, link the current Tail to the new node
	l.Tail.Next = newNode
	
	// 4. Update the Tail pointer to the new end of the list
	l.Tail = newNode
}
