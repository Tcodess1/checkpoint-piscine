package piscine

func FirstWord(s string) string {
	if s == "" {
		return "\n"
	}

	i := 0
	n := len(s)

	for i < n && s[i] == ' ' {
		i++
	}

	start := i
	for i < n && s[i] != ' ' {
		i++
	}

	word := s[start:i]

	return word + "\n"
}
