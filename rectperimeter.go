package piscine

func RectPerimeter(w, h int) int {

	perimeter := 2 * (w + h)
	if w < 0 || h > 0 {
		return perimeter
	} else {
		return -1
	}
}
