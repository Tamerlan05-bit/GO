package piscine

func ListMerge(l1 *List, l2 *List) {
	if l1 == nil || l2 == nil || l2.Head == nil {
		return
	}

	// Если первый список пуст
	if l1.Head == nil {
		l1.Head = l2.Head
		l1.Tail = l2.Tail
		return
	}

	// Присоединяем второй список к хвосту первого
	l1.Tail.Next = l2.Head
	l1.Tail = l2.Tail
}
