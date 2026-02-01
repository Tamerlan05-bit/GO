package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	// Если индекс отрицательный, возвращаем nil
	if pos < 0 {
		return nil
	}

	current := l
	// Шагаем по списку pos раз
	for i := 0; i < pos; i++ {
		// Если список закончился раньше времени
		if current == nil {
			return nil
		}
		current = current.Next
	}

	return current
}
