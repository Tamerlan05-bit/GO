package piscine

// types are already defined in your other files, so we skip them here

func ListSize(l *List) int {
	count := 0
	current := l.Head

	for current != nil {
		count++
		current = current.Next
	}

	return count
}
