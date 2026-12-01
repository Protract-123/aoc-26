package one

import (
	"AoC-26/output"
	"cmp"
	_ "embed"
	"maps"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

//go:embed input
var input string

func getResult(sortFunc func(int, int) int) int {
	numbers := strings.Split(input, "\n")

	counts := make(map[string]int, len(numbers))
	for _, number := range numbers {
		counts[number]++
	}

	sortedNumbers := slices.SortedFunc(maps.Keys(counts), func(a string, b string) int {
		return sortFunc(counts[a], counts[b])
	})

	product := 1
	for _, number := range sortedNumbers[0:3] {
		num, err := strconv.Atoi(strings.TrimSpace(number))
		if err != nil {
			panic(err)
		}

		product *= num
	}

	return product
}

func Run() {
	productOne := getResult(func(a int, b int) int {
		return cmp.Compare(b, a)
	})

	lipgloss.Println(output.Label.Render("part 1 result is:"), output.Answer.Render(strconv.Itoa(productOne)))

	productTwo := getResult(func(a int, b int) int {
		return cmp.Compare(a, b)
	})

	lipgloss.Println(output.Label.Render("part 2 result is:"), output.Answer.Render(strconv.Itoa(productTwo)))
}
