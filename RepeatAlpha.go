package piscine

func RepeatAlpha(s string) string{
	result := []rune{}

	for _, r:=range s{
		var count int

		if r>= 'a' && r<= 'z' {
			count = int(r -'a' +1)
		}else if r>= 'A' && r<='Z'{
			count = int(r -'A' +1)
		}else {
			result = append(result, r)
			continue
		}

		for i:=0; i < count; i++ {
			result =append(result,r)
		}
	}
	return string(result)
}
