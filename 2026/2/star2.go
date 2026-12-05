package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

//go:embed sample.txt
var sample string

var chars = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

var charOrder = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

var charsAndAmount = map[rune]int{}

func main() {
	f := strings.TrimSpace(input)
	var distance int

	for _, c := range f {
		charsAndAmount[c]++
	}

	fmt.Println(charsAndAmount)

	rearangedOrder := strings.Repeat("r", charsAndAmount['r'])
	for i := 5; i > 0; i-- {
		rearangedOrder += strings.Repeat(string(charOrder[i]), charsAndAmount[charOrder[i]])
	}

	fmt.Println(rearangedOrder)

	f = rearangedOrder
	previousChar := 'r'
	for _, c := range f {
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
