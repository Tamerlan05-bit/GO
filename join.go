package piscine

func Join(strs []string, sep string) string {
	result := ""

	for i, str := range strs {
		result += str
		// add separator if not the last element
		if i != len(strs)-1 {
			result += sep
		}
	}

	return result
}
