package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("../input.txt")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)

	var barcodes [][]byte
	for scanner.Scan() {
		line := []byte(scanner.Text())
		barcodes = append(barcodes, line)
	}
	if err = scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(barcodes)
}