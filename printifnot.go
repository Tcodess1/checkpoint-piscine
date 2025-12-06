package piscine

func PrintIfNot(s string) string {
	if len(s) == 0 {
		return "G\n"
	} else if len(s) < 3 {
		return "G\n"
	} else {
		return "Invalid Output\n"
	}
}
