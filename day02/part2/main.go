package main

import (
	"io"
	"os"
	"slices"
	"fmt"
	"github.com/raswonders/aoc2026/day02/color"
)

func main() {
	f, err := os.OpenFile("../input.txt", os.O_RDONLY, 0644)
	if err != nil {
		panic(err)
	}

	input, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}
 
	n := 0
	for _, wp := range input {
		if _, ok := color.Codes[string(wp)]; !ok {
			continue
		}
		input[n] = wp
		n++
	}
	input = input[:n]

	slices.SortFunc(input, func(a, b byte) int {
		return color.Distances[string(b)] - color.Distances[string(a)]
	})
	
	total := color.GetTotal(input)
	fmt.Printf("The robot has traveled on sorted input %d in total.\n", total)
}
