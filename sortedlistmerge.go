package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	// Пустые списки
	if n1 == nil {
		return n2
	}
	if n2 == nil {
		return n1
	}

	// Определяем новую голову
	var head *NodeI
	if n1.Data < n2.Data {
		head = n1
		n1 = n1.Next
	} else {
		head = n2
		n2 = n2.Next
	}

	current := head

	// Слияние двух отсортированных списков
	for n1 != nil && n2 != nil {
		if n1.Data < n2.Data {
			current.Next = n1
			n1 = n1.Next
		} else {
			current.Next = n2
			n2 = n2.Next
		}
		current = current.Next
	}

	// Прикрепляем оставшийся список
	if n1 != nil {
		current.Next = n1
	} else {
		current.Next = n2
	}

	return head
}
