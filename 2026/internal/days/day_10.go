package days

import (
	"fmt"
	"log"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/dsa"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/types"
)

func Day10() {
	fmt.Println("2026 Day 10 Part 1:", day10Part1("inputs/day_10/test.txt"))
	fmt.Println("2026 Day 10 Part 2:", day10Part2("inputs/day_10/input.txt"))
}

type Day10Cell string

const (
	Wall    Day10Cell = "#"
	Robot   Day10Cell = "@"
	Shelter Day10Cell = "S"
	Path    Day10Cell = "."
)

func day10Part1(path string) int {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 10 Part 1: %s", err)
	}

	grids := [][][]Day10Cell{}
	robotsPerGrid := [][][]int{}

	for _, rawGrid := range strings.Split(input, "\n\n") {
		grid := [][]Day10Cell{}
		robots := [][]int{}
		for i, line := range strings.Split(rawGrid, "\n") {
			row := []Day10Cell{}
			for j, cell := range strings.Split(line, "") {
				if cell == string(Wall) {
					row = append(row, Wall)
				}
				if cell == string(Robot) {
					row = append(row, Robot)
					robots = append(robots, []int{i, j})
				}
				if cell == string(Shelter) {
					row = append(row, Shelter)
				}
				if cell == string(Path) {
					row = append(row, Path)
				}
			}
			grid = append(grid, row)
		}
		robotsPerGrid = append(robotsPerGrid, robots)
		grids = append(grids, grid)
	}

	// For every grid, Find every robot (@) then we need to do bfs to find the closest reachable Shelter (S)
	for gridIdx, grid := range grids {
		robots := robotsPerGrid[gridIdx]

		// For every robot do BFS to nearest Shelter (S)
		for _, robot := range robots {
			fmt.Printf("Looking at robot %v\n", robot)
			// Set up queue and add the first robot
			queue := dsa.NewQueue[Day10Data]()
			queue.Enqueue(Day10Data{types.NewPoint(robot[0], robot[1]), 0})

			visited := map[types.Point]bool{}

			for queue.Size() > 0 {
				cur := queue.Dequeue()
				curPoint := cur.point
				// Check if its a Shelter
				if grid[curPoint.Row][curPoint.Col] == Shelter {
					fmt.Println("Found Shelter! Took", cur.dist, "steps")
				}

				// Visit neighbors
				for _, n := range day10FindNeighbors(curPoint, grid) {
					// If we have not visited this neighbor, go to it
					if _, ok := visited[n]; ok {
						// We've been here before
						continue
					}

					visited[n] = true
					queue.Enqueue(Day10Data{types.NewPoint(n.Row, n.Col), cur.dist + 1})
				}
			}
		}

	}

	return 0
}

func day10FindNeighbors(p types.Point, grid [][]Day10Cell) []types.Point {
	directions := map[string][]int{
		"down":  {-1, 0},
		"up":    {1, 0},
		"right": {0, 1},
		"left":  {0, -1},
	}

	n := []types.Point{}
	for _, dir := range directions {
		dx, dy := p.Row+dir[0], p.Col+dir[1]
		if dx < 0 && dx >= len(grid) && dy < 0 && dy >= len(grid[dx]) {
			continue
		}
		// Can only move there if point is .
		if grid[dx][dy] != Path {
			continue
		}
		n = append(n, types.NewPoint(dx, dy))
	}

	return n
}

type Day10Data struct {
	point types.Point
	dist  int
}

func day10PrintGrids(grids [][][]Day10Cell) {
	for _, grid := range grids {
		for _, row := range grid {
			for _, col := range row {
				fmt.Print(col)
			}
			fmt.Println()
		}
		fmt.Println("======================")
	}
}

func day10Part2(path string) int {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 10 Part 2: %s", err)
	}
	_ = input

	return 0
}
