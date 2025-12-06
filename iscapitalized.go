package piscine

func IsCapitalized(s string) bool {
	if len(s) == 0 {
		return false
	}

	inWord := false

	for _, r := range s {
		if r == ' ' {
			inWord = false
			continue
		}

		if !inWord {
			if r >= 'a' && r <= 'z' {
				return false
			}
			inWord = true
		}
	}

	return true
}
