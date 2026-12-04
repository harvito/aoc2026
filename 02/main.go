package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	// sequence := "roygbv"
	index := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	charCounts := make(map[byte]int)

	count := 0
	scanner := bufio.NewScanner(file)
	position := 0
	for scanner.Scan() {
		for i := 0; i < len(scanner.Text()); i++ {
			char := scanner.Text()[i]
			charCounts[char]++

			targetIndex, valid := index[char]
			if !valid {
				continue
			}

			distance := 0
			if targetIndex == position {
				distance = 6
			} else {
				distance = (targetIndex - position + 6) % 6
			}

			count += distance
			position += distance
			position %= 6
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.txt:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", count)

	p2Dist := 0
	p2Dist += (charCounts['r']) * 6
	p2Dist += 5 // r to v
	p2Dist += (charCounts['v'] - 1) * 6
	p2Dist += 4 // v to g
	p2Dist += (charCounts['g'] - 1) * 6
	p2Dist += 5 // g to y
	p2Dist += (charCounts['y'] - 1) * 6
	p2Dist += 5 // y to o
	p2Dist += (charCounts['o'] - 1) * 6

	fmt.Println("Part 2:", p2Dist)
}
