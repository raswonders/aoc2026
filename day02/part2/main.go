package main

import (
	"fmt"
	"github.com/raswonders/aoc2026/day02/color"
	"os"
	"slices"
)

func main() {
	input, err := os.ReadFile("../input.txt")
	if err != nil {
		panic(err)
	}

	n := 0
	for _, wp := range input {
		if _, ok := color.Codes[wp]; !ok {
			continue
		}
		input[n] = wp
		n++
	}
	input = input[:n]

	slices.SortFunc(input, func(a, b byte) int {
		return color.Distances[b] - color.Distances[a]
	})

	total := color.GetTotal(input)
	fmt.Printf("The robot has traveled on sorted input %d in total.\n", total)
}
