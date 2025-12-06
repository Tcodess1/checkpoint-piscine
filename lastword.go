package piscine

func LastWord(s string) string {
	runes := []rune(s)

	i := len(runes) - 1
	for i >= 0 && runes[i] == ' ' {
		i--
	}

	if i < 0 {
		return "\n"
	}

	end := i

	for i >= 0 && runes[i] != ' ' {
		i--
	}

	return string(runes[i+1:end+1]) + "\n"
}
