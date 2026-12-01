package days

import (
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day1() {
	fmt.Println("2026 Day 1 Part 1:", day1Part1("inputs/day_1/input.txt"))
	fmt.Println("2026 Day 1 Part 2:", day1Part2("inputs/day_1/input.txt"))
}

// Day 1 Part 1 is to find the 3 most common numbers in the list
// Use a map that contains [A : B] where A is the ID and B is the count
// Then sort based on B
func day1Part1(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 1 Part 1: %s", err)
	}

	idCounts := map[int]int{}

	for _, line := range input {
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("ERROR: 2026 Day 1 Part 1: invalid number %q: %s", line, err)
		}
		idCounts[id]++
	}

	// Sort & find the top 3
	ids := slices.Collect(maps.Keys(idCounts))
	slices.SortFunc(ids, func(a, b int) int {
		if idCounts[a] > idCounts[b] {
			return -1
		}
		return 1
	})

	res := ids[0] * ids[1] * ids[2]
	fmt.Println("Top 3:", ids[0], ids[1], ids[2])

	// Part 2 - Least 3 common
	slices.Reverse(ids)
	res = ids[0] * ids[1] * ids[2]
	fmt.Println("Bottom3:", ids[0], ids[1], ids[2])

	return res
}

func day1Part2(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 1 Part 2: %s", err)
	}
	_ = input

	return 0
}
