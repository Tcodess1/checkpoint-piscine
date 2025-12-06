package piscine

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := false
	if n < 0 {
		negative = true
		n = -n
	}

	digits := []rune{}
	for n > 0 {
		d := n % 10
		digits = append([]rune{rune('0' + d)}, digits...)
		n /= 10
	}

	if negative {
		digits = append([]rune{'-'}, digits...)
	}

	return string(digits)
}
