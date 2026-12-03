package days

import (
	"fmt"
	"log"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

const day2Colors = "roygbv"

func Day2() {
	fmt.Println("2026 Day 2 Part 1:", day2Part1("inputs/day_2/input.txt"))
	fmt.Println("2026 Day 2 Part 2:", day2Part2("inputs/day_2/input.txt"))
}

// day2Part1 returns the total distance the robot travels following the
// program in order.
func day2Part1(path string) int {
	program := day2ReadProgram(path)

	pos := 0
	sum := 0
	for _, x := range program {
		sum += day2Distance(pos, x)
		pos = x
	}

	return sum
}

// day2Part2 returns the total distance after rearranging the program so that
// each instruction moves the robot as far as possible.
func day2Part2(path string) int {
	program := day2ReadProgram(path)

	counts := [6]int{}
	for _, x := range program {
		counts[x]++
	}

	pos := 0
	sum := 0
	for range program {
		// k = 0 is the farthest move (distance 6), k = 5 is the nearest (distance 1).
		for k := range 6 {
			c := util.EuclideanMod(pos-k, 6)
			if counts[c] > 0 {
				counts[c]--
				sum += 6 - k
				pos = c
				break
			}
		}
	}

	return sum
}

// day2Distance returns how far the robot travels from pos to the next
// waypoint of color to. Staying on the same color means a full lap (6).
func day2Distance(pos, to int) int {
	if pos == to {
		return 6
	}
	return util.EuclideanMod(to-pos, 6)
}

// day2ReadProgram reads the input and converts each color to its index in
// day2Colors.
func day2ReadProgram(path string) []int {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 2: %s", err)
	}

	input = strings.TrimSpace(input)
	program := make([]int, 0, len(input))
	for _, ch := range input {
		idx := strings.IndexRune(day2Colors, ch)
		if idx < 0 {
			log.Fatalf("ERROR: 2026 Day 2: invalid color %q", ch)
		}
		program = append(program, idx)
	}

	return program
}
