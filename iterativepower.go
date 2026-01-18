package piscine

func IterativePower(nb int, power int) int {
	if nb < 0 || nb > 20 {
		return 0
	}

	result := 1
	for i := 1; i < power; i++ {
		result *= nb
	}

	return result
}
