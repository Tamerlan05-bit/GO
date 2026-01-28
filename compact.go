package piscine

func Compact(ptr *[]string) int {
	original := *ptr
	compacted := []string{}

	for _, v := range original {
		if v != "" {
			compacted = append(compacted, v)
		}
	}

	*ptr = compacted
	return len(compacted)
}
