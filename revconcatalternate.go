package piscine

func RevConcatAlternate(slice1, slice2 []int) []int {
	i := len(slice1) - 1
	j := len(slice2) - 1

	var result []int

	for i > j {
		result = append(result, slice1[i])
		i--
	}
	for j > i {
		result = append(result, slice2[j])
		j--
	}

	for i >= 0 && j >= 0 {
		result = append(result, slice1[i])
		result = append(result, slice2[j])
		i--
		j--
	}

	// If slice2 is empty, only slice1 elements remain
	for i >= 0 {
		result = append(result, slice1[i])
		i--
	}

	return result
}
