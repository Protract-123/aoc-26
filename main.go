package main

import (
	"aoc-26/days/one"
	"aoc-26/days/two"
	"aoc-26/output"
	"fmt"
	"strconv"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

const DAYS = 10

func main() {
	var day int

	options := make([]huh.Option[int], 0, DAYS)
	for i := 1; i < 10; i++ {
		key := "Day " + strconv.Itoa(i)
		options = append(options, huh.NewOption(key, i))
	}

	err := huh.NewSelect[int]().
		Title("Choose a Day").
		Options(options...).
		Value(&day).
		WithTheme(huh.ThemeFunc(huh.ThemeBase16)).
		Run()

	if err != nil {
		panic(err)
	}

	fmt.Print("\n")
	lipgloss.Println(output.Answer.Render("Day " + strconv.Itoa(day) + " Selected"))

	switch day {
	case 1:
		one.Run()
	case 2:
		two.Run()
	default:
		lipgloss.Println(output.Error.Render("day has not been implemented yet"))
	}
}
