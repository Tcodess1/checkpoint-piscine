package piscine

func ZipString(s string) string {
	runes := []rune(s)
	n := len(runes)
	if n == 0 {
		return ""
	}

	result := ""
	i := 0

	for i < n {
		count := 1
		current := runes[i]
		for i+1 < n && runes[i+1] == current {
			count++
			i++
		}

		result += string(rune('0'+count)) + string(current)
		i++
	}

	return result
}
