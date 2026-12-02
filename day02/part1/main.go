package main

import (
	"fmt"
	"io"
	"os"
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

	total := color.GetTotal(input)
	fmt.Printf("The robot has traveled %d in total.\n", total)
}