package piscine

func HashCode(dec string) string {
	size := len(dec)
	result := ""

	for i := 0; i < size; i++ {
		ascii := int(dec[i])
		hashed := (ascii + size) % 127
		if hashed < 33 {
			hashed += 33
		}

		result += string(rune(hashed))
	}

	return result
}
