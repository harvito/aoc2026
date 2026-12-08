package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type point struct {
	row int
	col int
}

func hasMarker(grid [][]byte, p point) bool {
	return p.row >= 0 && p.row < len(grid) &&
		p.col >= 0 && p.col < len(grid[p.row]) &&
		grid[p.row][p.col] == '#'
}

func countSquares(grid [][]byte) int {
	squares := make(map[[4]point]bool)

	for rowNum, row := range grid {
		for colNum, char := range row {
			if char != '#' {
				continue
			}

			for otherRow := 0; otherRow < len(grid); otherRow++ {
				for otherCol := 0; otherCol < len(grid[otherRow]); otherCol++ {
					if grid[otherRow][otherCol] != '#' {
						continue
					}

					p := point{row: rowNum, col: colNum}
					q := point{row: otherRow, col: otherCol}
					if q.row == p.row && q.col == p.col {
						continue
					}

					rowDiff := q.row - p.row
					colDiff := q.col - p.col
					perpendicular := point{row: -colDiff, col: rowDiff}

					for _, cornerOffsetSign := range []int{-1, 1} {
						r := point{
							row: p.row + cornerOffsetSign*perpendicular.row,
							col: p.col + cornerOffsetSign*perpendicular.col,
						}
						s := point{
							row: q.row + cornerOffsetSign*perpendicular.row,
							col: q.col + cornerOffsetSign*perpendicular.col,
						}

						corners := [4]point{p, q, r, s}
						if !hasMarker(grid, r) || !hasMarker(grid, s) {
							continue
						}

						sort.Slice(corners[:], func(i, j int) bool {
							if corners[i].row == corners[j].row {
								return corners[i].col < corners[j].col
							}
							return corners[i].row < corners[j].row
						})
						squares[corners] = true
					}
				}
			}
		}
	}

	return len(squares)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := make([][]byte, 0)
	for scanner.Scan() {
		grid = append(grid, []byte(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.txt:", err)
		os.Exit(1)
	}

	nRows := len(grid)

	part1 := 0
	for rowNum, row := range grid {
		for colNum, character := range row {
			if character == '#' {
				for rightSideColNum := colNum + 1; rightSideColNum < len(row); rightSideColNum++ {
					if row[rightSideColNum] == '#' {
						sideLen := rightSideColNum - colNum
						lowerRowNum := rowNum + sideLen
						if lowerRowNum < nRows &&
							grid[lowerRowNum][colNum] == '#' &&
							grid[lowerRowNum][rightSideColNum] == '#' {
							part1++
						}
					}
				}
			}
		}
	}

	part2 := countSquares(grid)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)

}
