package days

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/dsa"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
	"github.com/JosueMolinaMorales/aoc/2026/internal/util/types"
)

func Day10() {
	fmt.Println("2026 Day 10 Part 1:", day10Part1("inputs/day_10/input.txt"))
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
		count := 0
		// For every robot do BFS to nearest Shelter (S)
		for _, robot := range robotsPerGrid[gridIdx] {
			count += day10Bfs(robot, grid)
		}
		sums = append(sums, count)
	}

	return day10Product(sums)
}

func day10Part2(path string) int {
	grids, robotsPerGrid := day10CreateGrids(path)

	// we need to move all the robots in a grid at the same time and get them to shelters
	// Find shortest path for this
	sums := []int{}
	for i, grid := range grids {
		sums = append(sums, day10Part2Bfs(robotsPerGrid[i], grid))
	}

	return day10Product(sums)
}

// day10Product multiplies every value in sums together.
func day10Product(sums []int) int {
	res := 1
	for _, sum := range sums {
		res *= sum
	}
	return res
}

type Day10Part2Data struct {
	path           int           // moves made so far
	robotPositions []types.Point // where every robot is
	minDist        int           // fewest moves still needed: the farthest robot's distance to a shelter
}

func day10HaveRobotsMoved(newPos []types.Point, oldPos []types.Point) bool {
	for i := range newPos {
		if newPos[i] != oldPos[i] {
			return true
		}
	}

	return false
}

// day10Part2Bfs returns the fewest broadcast moves that get every robot onto a
// shelter at the same time. It's an A* search: the heap pops the state with the
// smallest path + minDist first.
func day10Part2Bfs(robots []types.Point, grid [][]Day10Cell) int {
	// How far is every cell from the nearest Shelter? This never changes, so work it out once
	shelterDists := day10ShelterDistances(grid)

	queue := dsa.NewMinHeap(func(a Day10Part2Data, b Day10Part2Data) bool {
		return a.minDist+a.path < b.minDist+b.path
	})
	queue.PushItem(Day10Part2Data{
		path:           0,
		robotPositions: robots,
		minDist:        day10MaxDist(robots, shelterDists),
	})

	// Visited, since the path is growing every time, we cant look at path
	// we need to keep an eye on where our robots are. visited saves the fewest
	// moves we've found to get the robots into these positions
	visited := map[string]int{day10BuildVisitedKey(robots): 0}
	for queue.Len() > 0 {
		cur := queue.PopItem()

		// If we've since found a shorter way to these positions, this entry is out of date
		if cur.path > visited[day10BuildVisitedKey(cur.robotPositions)] {
			continue
		}

		// Check if all of the robots are on a shelter
		if day10AreRobotsOnShelters(cur.robotPositions, grid) {
			return cur.path
		}

		// We want to add every possible path we can take
		for d := range directions {
			// Move the robots, if possible
			newRobotPos := day10MoveRobots(cur.robotPositions, d, grid)
			// If none of the robots have moved, this is a waste of a move, continue
			if !day10HaveRobotsMoved(newRobotPos, cur.robotPositions) {
				continue
			}

			// Check if we've already seen these robots in these positions in as few moves
			key := day10BuildVisitedKey(newRobotPos)
			newPathLen := cur.path + 1
			if oldPathLen, ok := visited[key]; ok && oldPathLen <= newPathLen {
				continue
			}
			visited[key] = newPathLen

			queue.PushItem(Day10Part2Data{
				path:           newPathLen,
				robotPositions: newRobotPos,
				minDist:        day10MaxDist(newRobotPos, shelterDists),
			})
		}
	}

	log.Fatalf("ERROR: 2026 Day 10 Part 2: no way to get every robot onto a shelter")
	return 0
}

// day10MaxDist returns how far the farthest robot is from a shelter. Every
// move takes each robot at most one step closer, so the group needs at least
// this many more moves.
func day10MaxDist(robots []types.Point, shelterDists [][]int) int {
	maxDist := 0
	for _, r := range robots {
		maxDist = max(maxDist, shelterDists[r.Row][r.Col])
	}
	return maxDist
}

// day10ShelterDistances returns every cell's distance to its nearest shelter,
// or -1 if no shelter can be reached. It's one BFS that starts from every
// shelter at once.
func day10ShelterDistances(grid [][]Day10Cell) [][]int {
	dists := make([][]int, len(grid))
	queue := dsa.NewQueue[types.Point]()
	for i, row := range grid {
		dists[i] = make([]int, len(row))
		for j, cell := range row {
			dists[i][j] = -1
			if cell == Shelter {
				dists[i][j] = 0
				queue.Enqueue(types.NewPoint(i, j))
			}
		}
	}

	for queue.Size() > 0 {
		cur := queue.Dequeue()
		// Visit neighbors
		for _, d := range directions {
			n, ok := day10FindNeighbor(cur, d, grid)
			if !ok || dists[n.Row][n.Col] != -1 {
				continue
			}
			dists[n.Row][n.Col] = dists[cur.Row][cur.Col] + 1
			queue.Enqueue(n)
		}
	}

	return dists
}

// day10BuildVisitedKey turns the robot positions into a map key, such as "1,1;1,7;".
func day10BuildVisitedKey(robotPositions []types.Point) string {
	var sb strings.Builder
	for _, r := range robotPositions {
		sb.WriteString(strconv.Itoa(r.Row))
		sb.WriteByte(',')
		sb.WriteString(strconv.Itoa(r.Col))
		sb.WriteByte(';')
	}
	return sb.String()
}

func day10MoveRobots(robots []types.Point, nextMove Day10Direction, grid [][]Day10Cell) []types.Point {
	newPositions := make([]types.Point, len(robots))
	d := directions[nextMove]
	for i, r := range robots {
		if p, canMove := day10FindNeighbor(r, d, grid); canMove {
			newPositions[i] = p
		} else {
			// Keep positions same
			newPositions[i] = r
		}
	}
	return newPositions
}

func day10AreRobotsOnShelters(robots []types.Point, grid [][]Day10Cell) bool {
	for _, r := range robots {
		if grid[r.Row][r.Col] != Shelter {
			return false
		}
	}
	return true
}

// day10Bfs returns how many moves one robot needs to reach its nearest shelter.
func day10Bfs(robot types.Point, grid [][]Day10Cell) int {
	queue := dsa.NewQueue[Day10Data]()
	queue.Enqueue(Day10Data{robot, 0})

	visited := map[types.Point]bool{robot: true}

	for queue.Size() > 0 {
		cur := queue.Dequeue()
		// Check if its a Shelter
		if grid[cur.point.Row][cur.point.Col] == Shelter {
			return cur.dist
		}

		// Visit neighbors
		for _, d := range directions {
			n, ok := day10FindNeighbor(cur.point, d, grid)
			// If we have not visited this neighbor, go to it
			if !ok || visited[n] {
				continue
			}

			visited[n] = true
			queue.Enqueue(Day10Data{n, cur.dist + 1})
		}
	}

	return 0
}

// day10CreateGrids reads every region (separated by blank lines) into a grid,
// along with where the robots in it start.
func day10CreateGrids(path string) ([][][]Day10Cell, [][]types.Point) {
	input, err := io.ReadFileAsString(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 10: %s", err)
	}
	// Windows line endings would stop the blank-line split from working
	input = strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n"))

	grids := [][][]Day10Cell{}
	robotsPerGrid := [][]types.Point{}

	for _, rawGrid := range strings.Split(input, "\n\n") {
		grid := [][]Day10Cell{}
		robots := []types.Point{}
		for i, line := range strings.Split(rawGrid, "\n") {
			row := []Day10Cell{}
			for j, ch := range line {
				cell := Day10Cell(ch)
				switch cell {
				case Wall, Shelter, Path:
				case Robot:
					robots = append(robots, types.NewPoint(i, j))
				default:
					log.Fatalf("ERROR: 2026 Day 10: unknown cell %q", ch)
				}
				row = append(row, cell)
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
	if dx < 0 || dx >= len(grid) || dy < 0 || dy >= len(grid[dx]) {
		return types.Point{}, false
	}
	// Can only move there if point is . or S (a robot's starting spot is a path too)
	if grid[dx][dy] == Wall {
		return types.Point{}, false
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
	dist  int // moves from the robot's start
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
