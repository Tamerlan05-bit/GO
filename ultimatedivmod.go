package piscine

func UltimateDivMod(a *int, b *int) {
	if b == nil || *b == 0 {
		return // защита от деления на ноль
	}
	div := *a / *b
	mod := *a % *b
	*a = div
	*b = mod
}
