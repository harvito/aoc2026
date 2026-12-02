package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	counts := make(map[int]int) // dictionary int -> int
	var lines []int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Printf("Error converting line to int: %v\n", err)
			os.Exit(1)
		}
		if counts[line] == 0 {
			lines = append(lines, line)
		}
		counts[line]++
	}

	// sort descending
	sort.SliceStable(lines, func(i, j int) bool {
		return counts[lines[i]] > counts[lines[j]]
	})

	prod1 := 1
	for _, line := range lines[:3] { // first 3 elements
		// fmt.Printf("%d: %d\n", line, counts[line])
		prod1 *= line
	}
	fmt.Printf("Part 1: %d\n", prod1)

	prod2 := 1
	for _, line := range lines[len(lines)-3:] { // last 3 elements
		// fmt.Printf("%d: %d\n", line, counts[line])
		prod2 *= line
	}
	fmt.Printf("Part 2: %d\n", prod2)
}
