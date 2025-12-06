package piscine

import (
	"github.com/01-edu/z01"
	"unicode"
)

func PrintMemory(arr [10]byte) {
	hex := "0123456789abcdef"

	for i := 0; i < 10; i++ {

		z01.PrintRune(rune(hex[arr[i]>>4]))
		z01.PrintRune(rune(hex[arr[i]&0x0F]))

		if (i+1)%4 != 0 && i != 9 {
			z01.PrintRune(' ')
		}

		if (i+1)%4 == 0 {
			z01.PrintRune('\n')
		}
	}
	
	if 10%4 != 0 {
		z01.PrintRune('\n')
	}

	for i := 0; i < 10; i++ {
		if unicode.IsGraphic(rune(arr[i])) {
			z01.PrintRune(rune(arr[i]))
		} else {
			z01.PrintRune('.')
		}
	}

	z01.PrintRune('\n')
}
