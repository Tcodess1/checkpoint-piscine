package piscine

func NotDecimal(dec string) string {
	if dec == "" {
		return "\n"
	}

	dotIndex := -1
	for i := 0; i < len(dec); i++ {
		c := dec[i]

		if i == 0 && c == '-' {
			continue
		}

		if c == '.' {
			if dotIndex != -1 {
				return dec + "\n"
			}
			dotIndex = i
			continue
		}
		if c < '0' || c > '9' {
			return dec + "\n"
		}
	}

	if dotIndex == -1 {
		return dec + "\n"
	}

	allZero := true
	for i := dotIndex + 1; i < len(dec); i++ {
		if dec[i] != '0' {
			allZero = false
			break
		}
	}
	if allZero {
		return dec + "\n"
	}

	result := ""
	for i := 0; i < len(dec); i++ {
		if i != dotIndex {
			result += string(dec[i])
		}
	}

	return result + "\n"
}
