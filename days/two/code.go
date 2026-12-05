package two

import (
	"aoc-26/output"
	_ "embed"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

//go:embed input
var input string

var steps = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func getSteps(input string) int {
	currentChar := 'r'
	totalSteps := 0

	for _, char := range input {
		if char == currentChar {
			totalSteps += 6
		} else if steps[currentChar] < steps[char] {
			totalSteps += steps[char] - steps[currentChar]
		} else if steps[currentChar] > steps[char] {
			totalSteps += 6 - steps[currentChar] + steps[char]
		}

		currentChar = char
	}

	return totalSteps
}

func maxDistance(input string) int {
	counts := make(map[rune]int)

	for _, char := range input {
		counts[char]++
	}

	var sb strings.Builder
	sb.Grow(len(input))

	charOrder := "rvbgyo"

	for _, char := range charOrder {
		sb.WriteString(strings.Repeat(string(char), counts[char]))
	}

	return getSteps(sb.String())
}

func Run() {
	stepsOne := getSteps(strings.TrimSpace(input))

	lipgloss.Println(output.Label.Render("part 1 result is:"), output.Answer.Render(strconv.Itoa(stepsOne)))

	stepsTwo := maxDistance(strings.TrimSpace(input))

	lipgloss.Println(output.Label.Render("part 2 result is:"), output.Answer.Render(strconv.Itoa(stepsTwo)))
}
