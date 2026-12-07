package days

import (
	"fmt"
	"log"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day7() {
	fmt.Println("2026 Day 7 Part 1:", day7Part1("inputs/day_7/input.txt"))
	fmt.Println("2026 Day 7 Part 2:", day7Part2("inputs/day_7/input.txt"))
}

func day7Part1(path string) string {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 7 Part 1: %s", err)
	}

	// Starting at SHOVEL, branch out through the instructions until we can find its location
	point := day7FindLocation(day7ReadInstructions(input), map[string][]int{}, "SHOVEL")
	if point == nil {
		log.Fatalf("ERROR: 2026 Day 7 Part 1: couldn't find SHOVEL")
	}

	return fmt.Sprintf("%d,%d", point[0], point[1])
}

// day7ReadInstructions maps each location to the text after "is", such as
// "at 10606,13707" or "+17,-161 from A". If a location has more than one
// instruction, the last one wins.
func day7ReadInstructions(input []string) map[string]string {
	instructions := map[string]string{}
	for _, line := range input {
		split := strings.Split(line, " ")
		if len(split) < 3 {
			continue // blank line
		}
		instructions[split[0]] = strings.Join(split[2:], " ")
	}
	return instructions
}

var day7NumberRe = regexp.MustCompile(`[+-]?\d+`)

// day7ExtractNumbers returns every number in s, such as [17 -161] for "+17,-161".
func day7ExtractNumbers(s string) []int {
	res := []int{}
	for _, f := range day7NumberRe.FindAllString(s, -1) {
		num, err := strconv.Atoi(f)
		if err != nil {
			log.Fatalf("ERROR: 2026 Day 7: invalid number %q: %s", f, err)
		}
		res = append(res, num)
	}
	return res
}

func day7CalcDiffFromPoint(d []int, p []int) []int {
	return []int{
		p[0] + d[0],
		p[1] + d[1],
	}
}

func day7FindBetweenPoints(x []int, y []int) []int {
	return []int{
		(x[0] + y[0]) / 2,
		(x[1] + y[1]) / 2,
	}
}

// day7FindLocation returns the location of currLetter by following its
// instruction, finding any other letters it depends on first. It returns nil if
// a letter it depends on has no instruction. cache saves the letters we've
// already found so we don't have to calculate them again.
func day7FindLocation(instructions map[string]string, cache map[string][]int, currLetter string) []int {
	// Check the cache for the current letter
	if value, ok := cache[currLetter]; ok {
		return value
	}
	// No instruction for this letter means we don't know where it is
	text, ok := instructions[currLetter]
	if !ok {
		return nil
	}

	instruction := strings.Split(text, " ")
	var point []int
	switch {
	// Condition 1: 'at x,y'
	case instruction[0] == "at":
		point = day7ExtractNumbers(instruction[1])

	// Condition 2: 'dx,dy from x'
	case instruction[1] == "from":
		other := day7FindLocation(instructions, cache, instruction[2])
		if other == nil {
			return nil
		}
		point = day7CalcDiffFromPoint(day7ExtractNumbers(instruction[0]), other)

	// Condition 3: 'between x and y'
	default:
		pointx := day7FindLocation(instructions, cache, instruction[1])
		pointy := day7FindLocation(instructions, cache, instruction[3])
		if pointx == nil || pointy == nil {
			return nil
		}
		point = day7FindBetweenPoints(pointx, pointy)
	}

	// Save to cache
	cache[currLetter] = point
	return point
}

// day7Part2 finds X by treating every instruction as a linear equation and
// solving them all at once with Gaussian elimination. Each location is an
// unknown, and x and y use the same equations with different right-hand sides:
//
// A is at x,y            ->  A           = (x, y)
// B is dx,dy from A      ->  B - A       = (dx, dy)
// Z is between A and B   ->  2Z - A - B  = (0, 0)
func day7Part2(path string) string {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 7 Part 2: %s", err)
	}

	names, rows := day7BuildEquations(input)
	solution := day7Solve(rows, len(names))

	x, ok := solution[names["X"]]
	if !ok {
		log.Fatalf("ERROR: 2026 Day 7 Part 2: the instructions don't pin down X")
	}
	return fmt.Sprintf("%s,%s", x[0].RatString(), x[1].RatString())
}

// day7Equation is one instruction as an equation: the sum of coef[name] * name
// equals rhs, for x (rhs[0]) and y (rhs[1]).
type day7Equation struct {
	coef map[int]int64
	rhs  [2]int64
}

// day7BuildEquations turns every instruction into an equation. It keeps every
// line, including names with more than one instruction, because those extra
// lines are what let the unknowns cancel out. names maps each location to its
// column number.
func day7BuildEquations(input []string) (map[string]int, []day7Equation) {
	at := regexp.MustCompile(`^(\w+) is at (-?\d+),(-?\d+)$`)
	from := regexp.MustCompile(`^(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)$`)
	between := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

	names := map[string]int{}
	column := func(name string) int {
		if i, ok := names[name]; ok {
			return i
		}
		names[name] = len(names)
		return names[name]
	}
	num := func(s string) int64 {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			log.Fatalf("ERROR: 2026 Day 7 Part 2: invalid number %q: %s", s, err)
		}
		return n
	}

	var rows []day7Equation
	for _, line := range input {
		if line == "" {
			continue
		}
		if m := at.FindStringSubmatch(line); m != nil {
			rows = append(rows, day7Equation{
				coef: map[int]int64{column(m[1]): 1},
				rhs:  [2]int64{num(m[2]), num(m[3])},
			})
		} else if m := from.FindStringSubmatch(line); m != nil {
			rows = append(rows, day7Equation{
				coef: map[int]int64{column(m[1]): 1, column(m[4]): -1},
				rhs:  [2]int64{num(m[2]), num(m[3])},
			})
		} else if m := between.FindStringSubmatch(line); m != nil {
			coef := map[int]int64{}
			coef[column(m[1])] += 2
			coef[column(m[2])] -= 1
			coef[column(m[3])] -= 1
			rows = append(rows, day7Equation{coef: coef})
		} else {
			log.Fatalf("ERROR: 2026 Day 7 Part 2: can't read instruction %q", line)
		}
	}

	return names, rows
}

// day7Solve runs Gaussian elimination on the equations and returns the (x, y)
// of every location the equations pin down, keyed by column. A location is
// pinned down when its row ends up with no other unknowns in it. Fractions are
// exact (big.Rat) because midpoints divide by 2.
func day7Solve(equations []day7Equation, numNames int) map[int][2]*big.Rat {
	// Each row is numNames coefficients, then the x and y right-hand sides.
	xCol, yCol := numNames, numNames+1
	rows := make([][]*big.Rat, len(equations))
	for i, eq := range equations {
		row := make([]*big.Rat, numNames+2)
		for j := range row {
			row[j] = new(big.Rat)
		}
		for col, v := range eq.coef {
			row[col].SetInt64(v)
		}
		row[xCol].SetInt64(eq.rhs[0])
		row[yCol].SetInt64(eq.rhs[1])
		rows[i] = row
	}

	pivotRow := map[int]int{} // column -> the row whose leading 1 is in that column
	r := 0
	for col := 0; col < numNames && r < len(rows); col++ {
		// Find a row that still has this unknown in it
		p := -1
		for i := r; i < len(rows); i++ {
			if rows[i][col].Sign() != 0 {
				p = i
				break
			}
		}
		if p < 0 {
			continue // this unknown is free
		}
		rows[r], rows[p] = rows[p], rows[r]

		// Scale the row so this unknown has coefficient 1
		inv := new(big.Rat).Inv(rows[r][col])
		for k := col; k < len(rows[r]); k++ {
			rows[r][k].Mul(rows[r][k], inv)
		}

		// Remove this unknown from every other row
		for i := range rows {
			if i == r || rows[i][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(rows[i][col])
			for k := col; k < len(rows[i]); k++ {
				rows[i][k].Sub(rows[i][k], new(big.Rat).Mul(factor, rows[r][k]))
			}
		}

		pivotRow[col] = r
		r++
	}

	// Any leftover row with no unknowns must also have 0 on the right.
	for i := r; i < len(rows); i++ {
		if rows[i][xCol].Sign() != 0 || rows[i][yCol].Sign() != 0 {
			log.Fatalf("ERROR: 2026 Day 7 Part 2: the instructions contradict each other")
		}
	}

	solution := map[int][2]*big.Rat{}
	for col, pr := range pivotRow {
		pinned := true
		for k := 0; k < numNames; k++ {
			if k != col && rows[pr][k].Sign() != 0 {
				pinned = false // still depends on a free unknown
				break
			}
		}
		if pinned {
			solution[col] = [2]*big.Rat{rows[pr][xCol], rows[pr][yCol]}
		}
	}

	return solution
}
