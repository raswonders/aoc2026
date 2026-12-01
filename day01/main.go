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

func getSignificantCrates(crateStats map[string]int) ([]CrateCount, []CrateCount, error) {
	crates := []CrateCount{}
	for k, v := range crateStats {
		crates = append(crates, CrateCount{id: k, value: v})
	}

	slices.SortFunc(crates, func(a, b CrateCount) int {
		return a.value - b.value
	})

	return crates[:3], crates[len(crates) - 3:], nil
}

func getProduct(crateCounts []CrateCount) int {
	result := 1
	for _, c := range crateCounts {
		id, err := strconv.Atoi(c.id)
		if err != nil {
			panic(err)
		}
		result *= id
	}

	return result
}

func main() {
	f, err := os.OpenFile("input.txt", os.O_RDONLY, 0644) 
	if err != nil {
		panic(err)
	}
	defer f.Close()

	crateStats, err := getCrateStats(f)
	if err != nil {
		panic(err)
	}

	botCrates, topCrates, err := getSignificantCrates(crateStats)
	if err != nil {
		panic(err)
	}

	topProduct := getProduct(topCrates) 
	botProduct := getProduct(botCrates) 

	fmt.Printf("Multiple of three most common crates is %d\n", topProduct)
	fmt.Printf("Multiple of three least common crates is %d\n", botProduct)
}