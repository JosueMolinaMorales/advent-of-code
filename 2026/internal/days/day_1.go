package days

import (
	"cmp"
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

// day1Part1 returns the product of the 3 most common IDs.
func day1Part1(path string) int {
	ids := idsByFrequency(path)
	return productOfFirst3(ids)
}

// day1Part2 returns the product of the 3 least common IDs.
func day1Part2(path string) int {
	ids := idsByFrequency(path)
	slices.Reverse(ids)
	return productOfFirst3(ids)
}

// idsByFrequency reads the IDs in the file and returns the distinct IDs
// sorted from most to least common. Ties are broken by smaller ID first so the
// result is deterministic.
func idsByFrequency(path string) []int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 1: %s", err)
	}

	counts := map[int]int{}
	for _, line := range input {
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("ERROR: 2026 Day 1: invalid number %q: %s", line, err)
		}
		counts[id]++
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	return ids
}

func productOfFirst3(ids []int) int {
	if len(ids) < 3 {
		log.Fatalf("ERROR: 2026 Day 1: need at least 3 distinct IDs, got %d", len(ids))
	}
	return ids[0] * ids[1] * ids[2]
}
