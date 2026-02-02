package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}

	// Если список пуст или новый элемент меньше головы
	if l == nil || data_ref < l.Data {
		newNode.Next = l
		return newNode
	}

	current := l
	for current.Next != nil && current.Next.Data < data_ref {
		current = current.Next
	}

	// Вставляем новый узел
	newNode.Next = current.Next
	current.Next = newNode

	return l
}
