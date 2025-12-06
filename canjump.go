package piscine

func CanJump(num []uint) bool {
	if len(num) == 1 {
		return true
	}

	if len(num) == 0 {
		return false
	}

	pos := 0
	for {
		step := num[pos]

		if step == 0 {
			return false
		}

		next := int(step) + pos

		if next >= len(num) {
			return false
		}

		if next == len(num)-1 {
			return true
		}

		pos = next
	}

}
