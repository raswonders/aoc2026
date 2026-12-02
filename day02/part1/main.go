package main

import (
	"fmt"
	"github.com/raswonders/aoc2026/day02/color"
	"os"
)

func main() {
	input, err := os.ReadFile("../input.txt")
	if err != nil {
		panic(err)
	}

	total := color.GetTotal(input)
	fmt.Printf("The robot has traveled %d in total.\n", total)
}
