package piscine

func Slice(a []string, nbrs ...int) []string {
	n := len(a)

	if len(nbrs) == 0 {
		return nil
	}

	start := nbrs[0]
	if start < 0 {
		start = n + start
	}

	if len(nbrs) == 1 {
		if start < 0 || start > n {
			return nil
		}
		return a[start:]
	}

	end := nbrs[1]
	if end < 0 {
		end = n + end
	}

	if start < 0 || start > n || end < 0 || end > n || start >= end {
		return nil
	}

	return a[start:end]
}
