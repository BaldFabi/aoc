package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

//go:embed sample.txt
var sample string

func rows(fileContent string) []string {
	return strings.Split(fileContent, "\n")
}

func iterateRows(fileContent string, f func(int, int, string)) {
	rows := rows(fileContent)
	rowLen := len(rows[0])
	for i, row := range rows {
		if row == "" {
			continue
		}

		f(rowLen, i, row)
	}
}

type id struct {
	id    string
	count int
}

func main() {
	idsMap := make(map[string]int)
	iterateRows(input, func(rowLen int, i int, row string) {
		idsMap[row] += 1
	})

	var ids []id
	for k, v := range idsMap {
		ids = append(ids, id{id: k, count: v})
	}

	slices.SortFunc(ids, func(a id, b id) int {
		if a.count > b.count {
			return 1
		}
		return -1
	})

	sum := 1
	for i := 0; i < 3; i++ {
		id, _ := strconv.Atoi(ids[i].id)
		sum *= id
	}
	fmt.Println(sum)
}
