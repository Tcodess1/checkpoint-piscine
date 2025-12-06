package piscine

func FifthAndSkip(str string) string {

	if str == "" {
		return "\n"
	}

	chars := []rune{}
	for _, c := range str {
		if c != ' ' {
			chars = append(chars, c)
		}
	}

	if len(chars) < 5 {
		return "Invalid Input\n"
	}

	result := ""
	count := 0
	index := 0

	for index < len(chars) {
		if count == 5 {
			result += " "
			index++
			count = 0
			continue
		}

		result += string(chars[index])
		index++
		count++
	}

	return result + "\n"
}
