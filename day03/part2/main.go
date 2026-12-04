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
		Width:  len(grid[0]),
		Height: len(grid),
		Spot:   forest.Point{X: 0, Y: 0},
		Grid:   grid,
	}

	type Point = forest.Point
	var (
		A,
		B,
		C,
		D Point
	)

	squares := 0
	for {
		if f.IsTree() {
			A = f.Spot
			if A.X < f.Width - 1 {
				for f.MoveInRect(A.X + 1) {
					if f.IsTree() {
						B = f.Spot
						V := forest.NewVector(A, B)
						V90deg := forest.Rotate(V)	
						C = A
						C.AddVector(V90deg)
						D = B
						D.AddVector(V90deg)
						if f.IsTreeAt(C) && f.IsTreeAt(D) {
							squares++
						}
					}
				}
				f.Spot = A
			}
		}

		if !f.MoveNext() {
			break
		}
	}

	fmt.Printf("Total number of squares in forest is %d\n", squares)
}
