package piscine

import (
	"fmt"
	"os"
)

func printHelp() {
	fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
}

func invalid() {
	fmt.Println("Invalid Option")
	os.Exit(0)
}

func main() {
	if len(os.Args) == 1 {
		printHelp()
		return
	}

	args := os.Args[1:]
	for _, a := range args {
		if len(a) >= 2 && a[0] == '-' && a[1] == 'h' {
			printHelp()
			return
		}
	}

	var opts uint32 = 0

	for _, a := range args {
		if len(a) < 2 || a[0] != '-' {
			invalid()
		}
		for i := 1; i < len(a); i++ {
			ch := a[i]
			if ch < 'a' || ch > 'z' {
				invalid()
			}
			bit := uint32(ch - 'a')
			opts |= 1 << bit
		}
	}
	
	for byteIndex := 3; byteIndex >= 0; byteIndex-- {
		start := byteIndex * 8
		for b := 7; b >= 0; b-- {
			mask := uint32(1) << (start + b)
			if opts&mask != 0 {
				fmt.Print("1")
			} else {
				fmt.Print("0")
			}
		}
		if byteIndex > 0 {
			fmt.Print(" ")
		}
	}
	fmt.Print("\n")
}
