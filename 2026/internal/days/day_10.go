package days

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/dsa"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/types"
)

func Day10() {
	// fmt.Println("2026 Day 10 Part 1:", day10Part1("inputs/day_10/input.txt"))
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

	// we need to move all the robots in a grid at the same time and get them to shelters
	// Find shortest path for this

	// For every iteration we will have 4 moves we can make, U, D, L, R
	// We need to keep track of the Path so far
	sums := []int{}
	for i, grid := range grids {
		robots := robotsPerGrid[i]
		res := day10Part2Bfs(robots, grid)
		sums = append(sums, res)
		fmt.Printf("Grid %d got score of %d\n", i+1, res)
	}

	res := 1
	for _, sum := range sums {
		res *= sum
	}

	// 656877600: too high

	return res
}

type Day10Part2Data struct {
	path           int
	robotPositions []types.Point
	direction      Day10Direction
	minDist        int
}

func day10HaveRobotsMoved(newPos []types.Point, oldPos []types.Point) bool {
	for i := range newPos {
		if newPos[i] != oldPos[i] {
			return true
		}
	}

	return false
}

func day10Part2Bfs(robots []types.Point, grid [][]Day10Cell) int {
	queue := dsa.NewMinHeap(func(a Day10Part2Data, b Day10Part2Data) bool {
		return a.minDist+a.path < b.minDist+b.path
	})
	queue.PushItem(Day10Part2Data{
		path:           0,
		robotPositions: robots,
		direction:      Up,
		minDist:        math.MaxInt,
	})

	// Visited, since the path is growing every time, we cant look at path
	// we need to keep an eye on where our robots are
	// if all three robots land on the same spot and we've seen  them in this spot before about to go in the same direction, theres no
	// need to follow this path again
	visited := map[string]int{}
	for queue.Len() > 0 {
		cur := queue.PopItem()
		// fmt.Println("Looking at current state: ", cur)

		// Check if all of the robots are on a shelter
		if day10AreRobotsOnShelters(cur.robotPositions, grid) {
			// fmt.Println("All robots are on a shelter! took : ", cur.path)
			return cur.path
		}

		// We want to add every possible path we can take
		for d := range directions {
			// Move the robots, if possible
			newRobotPos := day10MoveRobots(cur.robotPositions, d, grid)
			// If none of the robots have moved, this is a waste of a move, continue
			if !day10HaveRobotsMoved(newRobotPos, cur.robotPositions) {
				// fmt.Println("--> Robots didnt move, pruning path")
				continue
			}

			// Check if we've already seen this
			key := day10BuildVisitedKey(newRobotPos)
			newPathLen := cur.path + 1
			if oldPathLen, ok := visited[key]; ok && oldPathLen <= newPathLen {
				// We've already seen these robots in these positions facing this direction
				continue
			}
			visited[key] = newPathLen

			// How far are we away from the Shelter?
			maxDist := 0
			for _, r := range newRobotPos {
				maxDist = max(maxDist, day10Bfs(r, grid))
			}

			queue.PushItem(Day10Part2Data{
				path:           cur.path + 1,
				robotPositions: newRobotPos,
				direction:      d,
				minDist:        maxDist,
			})
		}

	}
	return 0
}

func day10BuildVisitedKey(robotPositions []types.Point) string {
	return fmt.Sprintf("%v-%s", robotPositions)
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

	for _, rawGrid := range strings.Split(input, "\n\r") {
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
	if grid[dx][dy] != Path && grid[dx][dy] != Shelter && grid[dx][dy] != Robot {
		return types.NewPoint(0, 0), false
	}

	return types.NewPoint(dx, dy), true
}

var directions = map[Day10Direction][]int{
	Up:    {-1, 0},
	Down:  {1, 0},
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
