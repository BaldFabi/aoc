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

func rows(fileContent string) []string {
	return strings.Split(fileContent, "\n")
}

/*
 * 52649 too high
 * 77 wrong
 */

func main() {
	input = strings.TrimSpace(input)
	rows := rows(input)

	var squares int

	var width, height int
	height = len(rows) - 1

	for ri, row := range rows {
		if ri == 0 {
			width = len(row) - 1
		}
		if ri == height {
			break
		}

		fmt.Println("-")
		for ci, cell := range row {
			if cell == '#' && ci == width || cell == '.' {
				continue
			}

			// find next tree in line
			for nCI, nCell := range row[ci+1:] {
				if nCell == '.' {
					continue
				}

				gap := nCI + 1

				if ri+gap < height+1 && rows[ri+gap][ci] == '#' && rows[ri+gap][nCI+1] == '#' {
					squares++
				}

				// find a pair in the following rows
				//for nRI, nRow := range rows[ri+1:] {
				//if nRow[ci] == '#' && nRow[nCI+ci+1] == '#' {
				//fmt.Println("found in", ri, ":", ci, " ", ri, ":", nCI, " ", nRI, ":", ci, " ", nRI, ":", nCI+ci+1)
				//squares++
				//}
				//}
			}
		}
	}

	fmt.Println(squares)
}
