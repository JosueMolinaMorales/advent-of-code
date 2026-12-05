package days

import (
	"fmt"
	"log"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day5() {
	fmt.Println("2026 Day 5 Part 1:", day5Part1("inputs/day_5/input.txt"))
	fmt.Println("2026 Day 5 Part 2:", day5Part2("inputs/day_5/input.txt"))
}

func day5Part1(path string) int {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 5 Part 1: %s", err)
	}

	actions := day5ParseButtons(input)
	actionKeys := slices.Collect(maps.Keys(actions))

	// Try every sequence of 1 to maxPresses buttons (buttons may repeat),
	// starting from a display of 0, and record the display each one produces.
	const maxPresses = 3
	seen := map[int]bool{}
	front := [][]string{{}}
	for range maxPresses {
		next := [][]string{}
		for _, seq := range front {
			for _, key := range actionKeys {
				// Copy so sequences never share a backing array.
				s := append(slices.Clone(seq), key)
				next = append(next, s)

				display := 0
				for _, k := range s {
					display = actions[k](display)
				}
				seen[display] = true
			}
		}
		front = next
	}
	sum := 0
	for display := range seen {
		sum += display
	}
	return sum
}

func day5Part2(path string) int {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 5 Part 2: %s", err)
	}

	// The screen shows at most 4 digits, so there are at most 10,000 states.
	return day5Bfs(0, day5ParseButtons(input))
}

// day5Bfs visits every display value reachable from start and returns their sum.
// A press that would leave 0..9999 does nothing, so it adds no new state.
func day5Bfs(start int, buttons map[string]func(int) int) int {
	const maxDisplay = 9999

	queue := []int{start}
	visited := map[int]bool{start: true}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, press := range buttons {
			next := press(node)
			// next < 0 catches int overflow from large multiplies.
			if next < 0 || next > maxDisplay || visited[next] {
				continue
			}
			visited[next] = true
			queue = append(queue, next)
		}
	}

	sum := 0
	for value := range visited {
		sum += value
	}
	return sum
}

// day5ParseButtons maps each button label in the input, such as "[*9]", to the
// function that button applies to the displayed value.
func day5ParseButtons(input string) map[string]func(display int) int {
	actions := map[string]func(display int) int{}

	// Append number [A]
	re := regexp.MustCompile(`\[(\d+)\]`)
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		num := day5Atoi(match[1])
		actions[match[0]] = func(display int) int {
			return day5AppendToScreen(display, num)
		}
	}

	// Multiply number [*A]
	re = regexp.MustCompile(`\[\*(\d+)\]`)
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		num := day5Atoi(match[1])
		actions[match[0]] = func(display int) int {
			return day5Multiply(display, num)
		}
	}

	// Divide number [/A]
	re = regexp.MustCompile(`\[/(\d+)\]`)
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		num := day5Atoi(match[1])
		actions[match[0]] = func(display int) int {
			return day5Divide(display, num)
		}
	}

	// Replace digits [A->B]
	re = regexp.MustCompile(`\[(\d+)->(\d+)\]`)
	for _, match := range re.FindAllStringSubmatch(input, -1) {
		from, to := match[1], match[2]
		actions[match[0]] = func(display int) int {
			return day5Replace(display, from, to)
		}
	}

	// Octal [oct]
	if strings.Contains(input, "[oct]") {
		actions["[oct]"] = day5Octal
	}

	// Backspace [bksp]
	if strings.Contains(input, "[bksp]") {
		actions["[bksp]"] = day5Backspace
	}

	return actions
}

// day5Atoi converts a number captured from a button label.
func day5Atoi(s string) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 5: invalid number %q: %s", s, err)
	}
	return num
}

// day5AppendToScreen handles [A]: appends number to the display (replacing a 0).
func day5AppendToScreen(display int, number int) int {
	// Atoi drops the leading zero, so "0"+"9" becomes 9.
	d, _ := strconv.Atoi(strconv.Itoa(display) + strconv.Itoa(number))
	return d
}

// day5Multiply handles [*A]: multiplies the display by number.
func day5Multiply(display int, number int) int {
	return display * number
}

// day5Divide handles [/A]: divides the display by number, rounded down.
func day5Divide(display int, number int) int {
	// Integer division already rounds down for non-negative values.
	return display / number
}

// day5Replace handles [A->B]: replaces every from in the display with to.
// from and to stay strings because this works on the display's digits.
func day5Replace(display int, from, to string) int {
	d, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(display), from, to))
	return d
}

// day5Octal handles [oct]: replaces the display with the digits of its octal form.
func day5Octal(display int) int {
	d, _ := strconv.Atoi(strconv.FormatInt(int64(display), 8))
	return d
}

// day5Backspace handles [bksp]: removes the rightmost digit (one digit becomes 0).
func day5Backspace(display int) int {
	s := strconv.Itoa(display)
	if len(s) == 1 {
		return 0
	}
	d, _ := strconv.Atoi(s[0 : len(s)-1])
	return d
}
