package piscine

func RetainFirstHalf(str string) string {

	half := len(str) / 2
	firstHalf := str[:half]
	if len(str) == 0 {
		return ""
	}
	if len(str) == 1 {
		return str
	}
	return firstHalf
}
