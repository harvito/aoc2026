package main

import (
	"bufio"
	"fmt"
	"os"
)

func minimumInstructions(barcode []byte) int {
	for period := 1; period <= len(barcode); period++ {
		valid := true
		color := make([]byte, period)

		for i, char := range barcode {
			if char == '?' {
				continue
			}

			slot := i % period
			if color[slot] != 0 && color[slot] != char {
				valid = false
				break
			}
			color[slot] = char
		}

		if valid {
			return period
		}
	}

	return len(barcode)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	part1 := 0
	var giantBarcode []byte
	for scanner.Scan() {
		barcode := []byte(scanner.Text())
		part1 += minimumInstructions(barcode)
		giantBarcode = append(giantBarcode, barcode...)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.txt:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", minimumInstructions(giantBarcode))
}
