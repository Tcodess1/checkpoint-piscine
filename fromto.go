package piscine

func FromTo(from int, to int) string {
	if from < 0 || from > 99 || to < 0 || to > 99 {
		return "Invalid\n"
	}
	out := ""
	step := 1
	if from > to {
		step = -1
	}
	first := true
	for i := from; ; i += step {
		if !first {
			out += ", "
		}
		first = false
		if i < 10 {
			out += "0" + string([]byte{'0' + byte(i)})
		} else {
			t := i / 10
			u := i % 10
			out += string([]byte{'0' + byte(t), '0' + byte(u)})
		}
		if i == to {
			break
		}
	}
	out += "\n"
	return out
}
