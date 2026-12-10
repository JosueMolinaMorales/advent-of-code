package days

import (
	"fmt"
	"log"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day9() {
	fmt.Println("2026 Day 9 Part 1:", day9Part1("inputs/day_9/input.txt"))
	fmt.Println("2026 Day 9 Part 2:", day9Part2("inputs/day_9/input.txt"))
}

func day9Part1(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 9 Part 1: %s", err)
	}
	_ = input

	// Read the input and create the grid
	grid := [][]string{}
	for _, line := range input {
		row := strings.Split(line, "")
		grid = append(grid, row)
	}

	/*
		| is a vertical trace. It connects to the tiles above and below it.
		- is a horizontal trace. It connects to its left and right.
		F connects to the tile below it and the tile to the right.
		7 connects to the tile below it and the tile to the left.
		L connects to the tile above it and the tile to the right.
		J connects to the tile above it and the tile to the left.
	*/

	// Loop through the grid and see where we can place a trace
	// Continue looping through until we didnt place any trace
	placedTrace := true
	for placedTrace {
		placedTrace = false
		for i, row := range grid {
			for j, col := range row {
				// Condition 1: Obstruction or already has a trace, skip
				if col != "." {
					continue
				}

				// Condition 2: Has a '.', find what trace to add
				// Get the neighbors of this tile. Any neighbor that has a trace
				// pointing at us means we MUST connect to that neighbor
				required := [][2]int{}
				for _, d := range day9Directions {
					if day9IsOutOfBounds(i+d[0], j+d[1], grid) {
						continue
					}
					neighbor := day9CharAt(i+d[0], j+d[1], grid)
					if day9Connects(neighbor, -d[0], -d[1]) {
						required = append(required, d)
					}
				}

				// Check every trace to see which ones fit here
				options := []string{}
				for trace := range day9Traces {
					// The trace has to connect to everything that points at us
					connectsAll := true
					for _, d := range required {
						if !day9Connects(trace, d[0], d[1]) {
							connectsAll = false
							break
						}
					}
					if !connectsAll {
						continue
					}

					// Everything the trace connects to has to be able to take it
					fits := true
					for _, d := range day9Traces[trace] {
						// Out of bounds, cant connect
						if day9IsOutOfBounds(i+d[0], j+d[1], grid) {
							fits = false
							break
						}
						neighbor := day9CharAt(i+d[0], j+d[1], grid)
						// An empty tile might connect back later, otherwise
						// the neighbor has to connect back to us
						if neighbor != "." && !day9Connects(neighbor, -d[0], -d[1]) {
							fits = false
							break
						}
					}
					if fits {
						options = append(options, trace)
					}
				}

				// If it has many options, we have to skip and come back to it
				// If there is only 1 way to place a trace, place it
				if len(options) == 1 {
					grid[i][j] = options[0]
					placedTrace = true
				}
			}
		}
	}

	// Now that we've deduced all that we can, add up the print time of every trace
	total := 0
	for i, row := range grid {
		for j, col := range row {
			// Obstructions and damaged traces we couldn't deduce don't count
			baseTime, ok := day9PrintTimes[col]
			if !ok {
				continue
			}
			// Position factor starts at 1, goes up by 1 for each tile
			// above and 1000 for each tile to the left
			positionFactor := 1 + i + 1000*j
			total += baseTime * positionFactor
		}
	}

	return total
}

// day9PrintTimes is the base print time in microseconds of each trace
var day9PrintTimes = map[string]int{
	"|": 2,
	"-": 3,
	"F": 5,
	"7": 7,
	"L": 11,
	"J": 13,
}

// day9Directions are the 4 neighbors as {row change, col change}: up, down, left, right
var day9Directions = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// day9Traces maps each trace to the 2 directions it connects to
var day9Traces = map[string][][2]int{
	"|": {{-1, 0}, {1, 0}},
	"-": {{0, -1}, {0, 1}},
	"F": {{1, 0}, {0, 1}},
	"7": {{1, 0}, {0, -1}},
	"L": {{-1, 0}, {0, 1}},
	"J": {{-1, 0}, {0, -1}},
}

// day9Connects returns true if the trace connects in the direction {di, dj}
func day9Connects(trace string, di, dj int) bool {
	for _, d := range day9Traces[trace] {
		if d[0] == di && d[1] == dj {
			return true
		}
	}
	return false
}

func day9IsVerticalConnection(c string) bool {
	return c == "|" || c == "F" || c == "7"
}

func day9CharAt(i, j int, grid [][]string) string {
	return grid[i][j]
}

func day9IsOutOfBounds(i, j int, grid [][]string) bool {
	return i < 0 || i >= len(grid) ||
		j < 0 || j >= len(grid[i])
}

func day9Part2(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 9 Part 2: %s", err)
	}
	_ = input

	return 0
}
