package day_one

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func GetResult(sortFunc func(int, int) int) {
	numbers := strings.Split(input, "\n")

	counts := make(map[string]int, len(numbers))
	for _, number := range numbers {
		counts[number]++
	}

	sortedNumbers := slices.SortedFunc(maps.Keys(counts), func(a string, b string) int {
		return sortFunc(counts[a], counts[b])
	})

	fmt.Printf("numbers are: %v\n", sortedNumbers[0:3])

	product := 1
	for _, number := range sortedNumbers[0:3] {
		num, err := strconv.Atoi(strings.TrimSpace(number))
		if err != nil {
			panic(err)
		}

		product *= num
	}

	fmt.Printf("product is: %d\n", product)
}

func Part1() {
	GetResult(func(a int, b int) int {
		return cmp.Compare(b, a)
	})
}

func Part2() {
	GetResult(func(a int, b int) int {
		return cmp.Compare(a, b)
	})
}
