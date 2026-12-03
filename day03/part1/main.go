package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/raswonders/aoc2026/day03/forest"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)

	var grid [][]byte
	for scanner.Scan() {
		row := []byte(scanner.Text())
		grid = append(grid, row)
	} 
	if err = scanner.Err(); err != nil {
		panic(err)
	}

	f := forest.Forest{
		Width: len(grid[0]),
		Height: len(grid),
		Pos: [2]int{0, 0},
		Grid: grid,
	}

	squares := 0
	for {
		square := forest.Square{} 
		if f.IsTree() {
			square.NW = f.Pos
			for f.MoveRight() {
				if f.IsTree() {
					square.NE = f.Pos
					square.CompleteSquare()
					if f.IsTreeAt(square.SW) && f.IsTreeAt(square.SE) {
						squares++
					}
				}
			}
			// move back where we left off 
			f.Pos = square.NW
		}
		if !f.MoveNext() {
			break
		}
	}
	
	fmt.Printf("Total number of squares in forest is %d\n", squares)
}
