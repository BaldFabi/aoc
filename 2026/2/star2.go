package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

//go:embed sample.txt
var sample string

func main() {
	chars := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	f := sample
	var distance int

	previousChar := 'r'
	for _, c := range f {
		if c == '\n' {
			continue
		}

		previous := chars[previousChar]
		current := chars[c]

		switch {
		case current > previous:
			distance += current - previous
		case current == previous:
			distance += len(chars)
		case current < previous:
			distance += current - previous + len(chars)
		}

		previousChar = rune(c)
	}

	fmt.Println(distance)
}
