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
	// Create grid
	grids, robotsPerGrid := day10CreateGrids(path)

	sums := []int{}
	for gridIdx, grid := range grids {
		robots := robotsPerGrid[gridIdx]
		count := 0
		// For every robot do BFS to nearest Shelter (S)
		for _, robot := range robots {
			// Set up queue and add the first robot
			count += day10Bfs(robot, grid)
		}
		sums = append(sums, count)
	}

	res := 1

	for _, sum := range sums {
		res *= sum
	}

	return res
}

func day10Part2(path string) int {
	grids, robotsPerGrid := day10CreateGrids(path)

	// For testing only worry about first grid and set of robots
	grid := grids[0]
	robots := robotsPerGrid[0]

	_ = grid
	_ = robots

	// we need to move all the robots in a grid at the same time and get them to shelters
	// Find shortest path for this

	// For every iteration we will have 4 moves we can make, U, D, L, R
	// We need to keep track of the Path so far

	// First thought, try every path

	return 0
}

type Day10Part2

func day10Part2Bfs(robots []types.Point, grid [][]Day10Cell) {
	queue := dsa.NewQueue[Day10Data]()
	queue.Enqueue(Day10Data{types.NewPoint(0, 0), []Day10Direction{
		Down,
		Up,
		Right,
		Left,
	}})

	for queue.Size() > 0 {
		curPath := queue.Dequeue().path
		// Move the robots, if possible
		robots = day10MoveRobots(robots, curPath[len(curPath)-1], grid)

		// Check if all of the robots are on a shelter
		if day10AreRobotsOnShelters(robots, grid) {
			fmt.Println("All robots are on a shelter! took : ", len(curPath))
		}

		// We want to add every possible path we can take
		queue.Enqueue(Day10Data{})

	}
}

func day10MoveRobots(robots []types.Point, nextMove Day10Direction, grid [][]Day10Cell) []types.Point {
	newPositions := []types.Point{}
	d := directions[nextMove]
	for _, r := range robots {
		p, canMove := day10FindNeighbor(r, d, grid)
		if !canMove {
			// Keep positions same
			newPositions = append(newPositions, r)
		} else {
			newPositions = append(newPositions, p)
		}
	}
	return newPositions
}

func day10AreRobotsOnShelters(robots []types.Point, grid [][]Day10Cell) bool {
	for _, r := range robots {
		if grid[r.Row][r.Col] != "S" {
			return false
		}
	}
	return true
}

func day10Bfs(robot types.Point, grid [][]Day10Cell) int {
	queue := dsa.NewQueue[Day10Data]()
	queue.Enqueue(Day10Data{robot, []Day10Direction{}})

	visited := map[types.Point]bool{}

	for queue.Size() > 0 {
		cur := queue.Dequeue()
		curPoint := cur.point
		// Check if its a Shelter
		if grid[curPoint.Row][curPoint.Col] == Shelter {
			return len(cur.path)
		}

		// Visit neighbors
		for p, d := range directions {
			n, ok := day10FindNeighbor(curPoint, d, grid)
			fmt.Println("Checkign neighbor", n)
			if !ok {
				continue
			}
			// If we have not visited this neighbor, go to it
			if _, ok := visited[n]; ok {
				// We've been here before
				continue
			}

			visited[n] = true
			queue.Enqueue(Day10Data{types.NewPoint(n.Row, n.Col), append(cur.path, p)})
		}
	}

	return 0
}

func day10CreateGrids(path string) ([][][]Day10Cell, [][]types.Point) {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 10 Part 1: %s", err)
	}

	grids := [][][]Day10Cell{}
	robotsPerGrid := [][]types.Point{}

	for _, rawGrid := range strings.Split(input, "\n\n") {
		grid := [][]Day10Cell{}
		robots := []types.Point{}
		for i, line := range strings.Split(rawGrid, "\n") {
			row := []Day10Cell{}
			for j, cell := range strings.Split(line, "") {
				if cell == string(Wall) {
					row = append(row, Wall)
				}
				if cell == string(Robot) {
					row = append(row, Robot)
					robots = append(robots, types.NewPoint(i, j))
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

	return grids, robotsPerGrid
}

func day10FindNeighbor(p types.Point, d []int, grid [][]Day10Cell) (types.Point, bool) {
	dx, dy := p.Row+d[0], p.Col+d[1]
	if dx < 0 && dx >= len(grid) && dy < 0 && dy >= len(grid[dx]) {
		return types.NewPoint(0, 0), false
	}
	// Can only move there if point is . or S
	if grid[dx][dy] != Path && grid[dx][dy] != Shelter {
		return types.NewPoint(0, 0), false
	}

	return types.NewPoint(dx, dy), true
}

var directions = map[Day10Direction][]int{
	Down:  {-1, 0},
	Up:    {1, 0},
	Right: {0, 1},
	Left:  {0, -1},
}

type Day10Direction string

const (
	Up    Day10Direction = "U"
	Right Day10Direction = "R"
	Down  Day10Direction = "D"
	Left  Day10Direction = "L"
)

type Day10Data struct {
	point types.Point
	path  []Day10Direction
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
