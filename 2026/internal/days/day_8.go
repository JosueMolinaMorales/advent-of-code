package days

import (
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day8() {
	// fmt.Println("2026 Day 8 Part 1:", day8Part1("inputs/day_8/input.txt"))
	fmt.Println("2026 Day 8 Part 2:", day8Part2("inputs/day_8/input.txt"))
}

func day8ParseInput(path string) (seed string, pwdStart, pwdLength int) {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 8 Part 1: %s", err)
	}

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

	return seed, pwdStart, pwdLength
}

func day8BuildPassword(seed string, pwdStart, pwdLength int) string {
	// Starting with n = 1, for every step, start at position n
	// take n letters, flip them and append to end
	// until we reach pwd start + pwd length
	var sb strings.Builder

	// Seed the string
	sb.Write([]byte(seed))
	n := 1
	for sb.Len() < (pwdStart + pwdLength + 1) {
		if n%10_000 == 0 {
			fmt.Println("On Step ", n)
		}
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

	return sb.String()
}

func day8Part1(path string) string {
	seed, pwdStart, pwdLength := day8ParseInput(path)
	genPassword := day8BuildPassword(seed, pwdStart, pwdLength)
	return genPassword[pwdStart-1 : pwdStart+pwdLength-1]
}

func day8Reverse(s string) []byte {
	r := []byte(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return r
}

func day8Part2(path string) string {
	seed, pwdStart, pwdLength := day8ParseInput(path)

	// Add 100000000000000 to password start value
	pwdStart += 100_000_000_000_000

	// Too long to build the string, so instead we figure out what each
	// letter was copied from until we land back inside of the seed
	var sb strings.Builder
	for p := pwdStart; p < pwdStart+pwdLength; p++ {
		sb.WriteByte(day8CharAt(seed, p))
	}

	return sb.String()
}

// day8CharAt returns the letter at position p (1-indexed) without building the string
func day8CharAt(seed string, p int) byte {
	// Positions inside of the seed are just the seed
	l := len(seed)
	if p <= l {
		return seed[p-1]
	}

	// Find the step n that wrote position p. Step n writes n letters, so
	// we want the smallest n where n(n+1)/2 >= p - l
	m := p - l
	n := max(int(math.Sqrt(float64(2*m))), 1)
	// sqrt can be off by a little, so nudge n until it fits
	for n*(n+1)/2 < m {
		n++
	}
	for n > 1 && (n-1)*n/2 >= m {
		n--
	}

	// How far into step n's block is p (0 indexed)
	k := p - (l + (n-1)*n/2) - 1

	// Step n copies positions n to 2n-1 and flips them, so
	// offset 0 is the last position of that window
	return day8CharAt(seed, 2*n-1-k)
}
