package days

import (
	"fmt"
	"log"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day3() {
	fmt.Println("2026 Day 3 Part 1:", day3Part1("inputs/day_3/input.txt"))
	fmt.Println("2026 Day 3 Part 2:", day3Part2("inputs/day_3/input.txt"))
}

func day3Part1(path string) int {
	input, err := io.ReadFileAs2DArray(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 3 Part 1: %s", err)
	}

	squareCount := 0
	for y, row := range input {
		for x, cell := range row {
			if cell != "#" {
				continue
			}
			// Treat (x, y) as the top-left corner. Each tree to its right sets a side length.
			for x2 := x + 1; x2 < len(row); x2++ {
				if row[x2] != "#" {
					continue
				}
				side := x2 - x
				if isTree(input, x, y+side) && isTree(input, x2, y+side) {
					squareCount++
				}
			}
		}
	}

	return squareCount
}

func day3Part2(path string) int {
	input, err := io.ReadFileAs2DArray(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 3 Part 2: %s", err)
	}

	return countRotatedSquares(input)
}

// countRotatedSquares counts squares at any rotation whose four corners are trees.
// x is the column, y is the row.
func countRotatedSquares(grid [][]string) int {
	// Largest step needed in any direction: the bigger of the grid's two dimensions.
	maxStep := len(grid)
	for _, row := range grid {
		maxStep = max(maxStep, len(row))
	}

	squareCount := 0
	for y1, row := range grid {
		for x1, cell := range row {
			if cell != "#" {
				continue
			}
			// The edge step (dx, dy) goes from corner 1 to corner 2. Requiring dx > 0 and
			// dy >= 0 picks exactly one of each square's four edges, so no square is counted twice.
			for dx := 1; dx < maxStep; dx++ {
				for dy := 0; dy < maxStep; dy++ {
					// Turning (dx, dy) by 90 degrees gives (-dy, dx).
					x2, y2 := x1+dx, y1+dy // corner 2
					x3, y3 := x2-dy, y2+dx // corner 3, diagonal from corner 1
					x4, y4 := x1-dy, y1+dx // corner 4
					if isTree(grid, x2, y2) && isTree(grid, x3, y3) && isTree(grid, x4, y4) {
						squareCount++
					}
				}
			}
		}
	}

	return squareCount
}

// isTree reports whether (x, y) is inside the grid and holds a tree.
func isTree(grid [][]string, x, y int) bool {
	if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[y]) {
		return false
	}
	return grid[y][x] == "#"
}
