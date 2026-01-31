package piscine

func ShoppingListSort(slice []string) []string {
	n := len(slice)
	
	// Standard Bubble Sort implementation
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			// Compare lengths of adjacent strings
			if len(slice[j]) > len(slice[j+1]) {
				// Swap if the current string is longer than the next
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
	
	return slice
}
