package days

import (
	"fmt"
	"log"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day4() {
	fmt.Println("2026 Day 4 Part 1:", day4Part1("inputs/day_4/input.txt"))
	fmt.Println("2026 Day 4 Part 2:", day4Part2("inputs/day_4/input.txt"))
}

func day4Part1(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 4 Part 1: %s", err)
	}

	total := 0
	for _, barcode := range input {
		total += day4MinInstructions(barcode)
	}

	return total
}

func day4Part2(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 4 Part 2: %s", err)
	}

	return day4MinInstructions(strings.Join(input, ""))
}

// day4MinInstructions returns the fewest instructions the printer needs to
// reproduce barcode. With p instructions, position i is printed by instruction
// i % p, so p works when no instruction has to print two different known colors.
// Returns 0 for an empty barcode.
func day4MinInstructions(barcode string) int {
	for p := 1; p <= len(barcode); p++ {
		if day4Fits(barcode, p) {
			return p
		}
	}
	return 0
}

// day4Fits reports whether p repeating instructions can print every known
// color in barcode. A '?' matches any color.
func day4Fits(barcode string, p int) bool {
	instructions := map[int]rune{} // instruction index -> color it must print
	for i, color := range barcode {
		if color == '?' {
			continue
		}
		if c, ok := instructions[i%p]; ok && c != color {
			return false
		}
		instructions[i%p] = color
	}
	return true
}
