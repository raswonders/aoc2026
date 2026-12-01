package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func getCrateStats(file *os.File) (map[string]int, error) {
	crateStats := map[string]int{}
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id := scanner.Text()
		crateStats[id] += 1
	}

	if err := scanner.Err(); err != nil {
		return crateStats, err
	} 

	return crateStats, nil
}

type CrateCount struct {
	id string
	value int
}
func getTopThreeCrates(crateStats map[string]int) ([]CrateCount, error) {
	crates := []CrateCount{}
	for k, v := range crateStats {
		crates = append(crates, CrateCount{id: k, value: v})
	}

	slices.SortFunc(crates, func(a, b CrateCount) int {
		return a.value - b.value
	})

	return crates[len(crates) - 3:], nil
}

func main() {
	f, err := os.OpenFile("input.txt", os.O_RDONLY, 644) 
	if err != nil {
		panic(err)
	}
	defer f.Close()

	crateStats, err := getCrateStats(f)
	if err != nil {
		panic(err)
	}

	topCrates, err := getTopThreeCrates(crateStats)
	if err != nil {
		panic(err)
	}

	result := 1
	for _, c := range topCrates {
		id, err := strconv.Atoi(c.id)
		if err != nil {
			panic(err)
		}
		result *= id
	}

	fmt.Printf("Multiple of three most common crates is %d\n", result)
}