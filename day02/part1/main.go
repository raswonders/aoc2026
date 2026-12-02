package main

import (
	"fmt"
	"io"
	"os"
)


func main() {
	wpValues := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	f, err := os.OpenFile("../input.txt", os.O_RDONLY, 0644)
	if err != nil {
		panic(err)
	}

	input, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}

	total := 0
	start := 0;
	for i := 0; i < len(input); i++ {
		val, ok := wpValues[string(input[i])]
		if !ok {
			continue
		}
		end := val 
		if start == end {
			total += 6 
			start = end
			continue
		}
		if start < end {
			total += end - start
			start = end
			continue
		}
		if start > end {
			total += 6 - (start - end)
			start = end 
			continue
		}
	} 

	fmt.Printf("The robot has traveled %d in total.\n", total)
}