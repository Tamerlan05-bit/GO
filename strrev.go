package piscine

func StrRev(s string) string {
	runes := []rune(s)           // конвертируем строку в руны, чтобы работать с UTF-8
	n := len(runes)
	for i := 0; i < n/2; i++ {   // меняем местами первый и последний, второй и предпоследний и т.д.
		runes[i], runes[n-1-i] = runes[n-1-i], runes[i]
	}
	return string(runes)          // обратно в строку
}
