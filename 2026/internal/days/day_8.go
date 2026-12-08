package days

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day8() {
	fmt.Println("2026 Day 8 Part 1:", day8Part1("inputs/day_8/input.txt"))
	fmt.Println("2026 Day 8 Part 2:", day8Part2("inputs/day_8/input.txt"))
}

func day8Part1(path string) string {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 8 Part 1: %s", err)
	}

	seed := ""
	pwdStart := 0
	pwdLength := 0
	re := regexp.MustCompile(`\d+`)
	for i, line := range input {
		switch i {
		case 0:
			seed = strings.Split(line, " ")[1]
		case 1:
			s, _ := strconv.Atoi(re.FindString(line))
			pwdStart = s
		default:
			s, _ := strconv.Atoi(re.FindString(line))
			pwdLength = s
		}
	}

	// Starting with n = 1, for every step, start at position n
	// take n letters, flip them and append to end
	// until we reach pwd start + pwd length
	var sb strings.Builder

	// Seed the string
	sb.Write([]byte(seed))
	n := 1
	for sb.Len() < (pwdStart + pwdLength + 1) {
		// At every step, start at position n-1
		// Take n letters, reverse and append to end
		add := sb.String()[n-1 : 2*n-1]
		// Reverse
		rev := day8Reverse(add)
		// Add to seed
		sb.Write(rev)
		// Increment n
		n++
	}

	return sb.String()[pwdStart-1 : pwdStart+pwdLength-1]
}

func day8Reverse(s string) []byte {
	r := []byte(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return r
}

func day8Part2(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 8 Part 2: %s", err)
	}
	_ = input

	return 0
}
