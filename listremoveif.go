package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	if l == nil || l.Head == nil {
		return
	}

	// Удаляем элементы в начале списка
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// Если список стал пустым
	if l.Head == nil {
		l.Tail = nil
		return
	}

	prev := l.Head
	curr := l.Head.Next

	for curr != nil {
		if curr.Data == data_ref {
			prev.Next = curr.Next
		} else {
			prev = curr
		}
		curr = curr.Next
	}

	// Обновляем Tail
	l.Tail = prev
}
