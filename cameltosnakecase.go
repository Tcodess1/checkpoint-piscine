package piscine

func CamelToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || (s[i] > 'Z' && s[i] < 'a') || s[i] > 'z' {
			return s
		}
	}

	if s[len(s)-1] >= 'A' && s[len(s)-1] <= 'Z' {
		return s
	}

	for i := 0; i < len(s)-1; i++ {
		if s[i] >= 'A' && s[i] <= 'Z' &&
			s[i+1] >= 'A' && s[i+1] <= 'Z' {
			return s
		}
	}

	result := ""

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c >= 'A' && c <= 'Z' {
			if i != 0 {
				result += "_"
			}
		}

		result += string(c)
	}

	return result
}
