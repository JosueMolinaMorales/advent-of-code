package days

import (
	"fmt"
	"log"
	"regexp"
	"strconv"

	"github.com/JosueMolinaMorales/aoc/2026/internal/util/io"
)

func Day6() {
	fmt.Println("2026 Day 6 Part 1:", day6Part1("inputs/day_6/input.txt"))
	fmt.Println("2026 Day 6 Part 2:", day6Part2("inputs/day_6/input.txt"))
}

type Graph map[string][]string

func (g Graph) AddEdge(a, b string) {
	g[a] = append(g[a], b)
	g[b] = append(g[b], a)
}

func day6Part1(path string) int {
	graph := day6ReadGraph(path)
	corners := day6Corners(graph)
	return day6Atoi(day6Middle(graph, corners))
}

// day6ReadGraph reads the instruction manual into a graph of connected lights.
// Each line is "ID-ID,ID,...": the first light connects to every light after the dash.
func day6ReadGraph(path string) Graph {
	input, err := io.ReadFileAsLines(path)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 6: %s", err)
	}

	graph := Graph{}
	re := regexp.MustCompile(`\d+`)
	for _, line := range input {
		ids := re.FindAllString(line, -1)
		if len(ids) == 0 {
			continue // blank line, such as the one after a trailing newline
		}
		for _, other := range ids[1:] {
			graph.AddEdge(ids[0], other)
		}
	}

	return graph
}

// day6Corners returns the corner lights: the only lights with exactly 2 connections.
func day6Corners(g Graph) []string {
	corners := []string{}
	for id, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		log.Fatalf("ERROR: 2026 Day 6: expected 4 corners, found %d", len(corners))
	}
	return corners
}

// day6Middle returns the light in the middle of the grid: the only light that
// is the same number of steps from all four corners.
func day6Middle(g Graph, corners []string) string {
	distances := make([]map[string]int, len(corners))
	for i, corner := range corners {
		distances[i] = day6bfs(g, corner)
	}

	for id := range g {
		if day6SameDistance(distances, id) {
			return id
		}
	}

	log.Fatalf("ERROR: 2026 Day 6: no light is equally far from all corners")
	return ""
}

// day6SameDistance reports whether id is the same distance away in every distance map.
func day6SameDistance(distances []map[string]int, id string) bool {
	for _, dists := range distances[1:] {
		if dists[id] != distances[0][id] {
			return false
		}
	}
	return true
}

func day6Atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("ERROR: 2026 Day 6: invalid light ID %q: %s", s, err)
	}
	return n
}

type Node struct {
	node string
	dist int
}

func day6bfs(g Graph, start string) map[string]int {
	dist := map[string]int{}
	queue := []Node{{start, 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if _, seen := dist[cur.node]; seen {
			continue // We've seen this
		}
		dist[cur.node] = cur.dist

		// visit neighbors
		for _, n := range g[cur.node] {
			if _, done := dist[n]; !done {
				queue = append(queue, Node{n, cur.dist + 1})
			}
		}
	}

	return dist
}

// day6Part2 returns the real "x,y" coordinates of light 2026 once the grid is
// lined up so lights 1, 2 and 3 sit at their required coordinates.
func day6Part2(path string) string {
	// We need to assign the light with ID 1 to (47, 30)
	// ID 2 (29, 59)
	// ID 3 (56, 35)
	// Then we need to find the coordinates of the light with ID 2026
	knownLocations := map[string][]int{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	return day6FindLight(path, knownLocations, "2026")
}

// day6FindLight builds the grid from the manual, lines it up with
// knownLocations, and returns the real "x,y" coordinates of target.
func day6FindLight(path string, knownLocations map[string][]int, target string) string {
	// Create the graph
	g := day6ReadGraph(path)
	// Find the corners
	corners := day6Corners(g)

	// Try each corner as (0, 0), and each corner on the same wall as it as
	// adjCorner. That's 4 x 2 = 8 ways to build the grid; one of them faces the
	// right way.
	for _, cornerA := range corners {
		distsA := day6bfs(g, cornerA)
		wallLength := day6WallLength(distsA, corners) // 40 for the real input

		for _, adjCorner := range corners {
			// Only corners on the same wall as corner A. The corner across
			// from A is twice as far away.
			if distsA[adjCorner] != wallLength {
				continue
			}

			coords := day6BuildCoords(g, distsA, adjCorner, wallLength)

			// Move light 1 over to its known point, and shift the rest by the same amount
			shiftX := knownLocations["1"][0] - coords["1"][0]
			shiftY := knownLocations["1"][1] - coords["1"][1]

			// If lights 2 and 3 also land on their known points, this is the way to go
			if day6LandsOn(coords, knownLocations, "2", shiftX, shiftY) &&
				day6LandsOn(coords, knownLocations, "3", shiftX, shiftY) {
				x := coords[target][0] + shiftX
				y := coords[target][1] + shiftY
				return fmt.Sprintf("%d,%d", x, y)
			}
		}
	}

	log.Fatalf("ERROR: 2026 Day 6: no corner puts lights 1, 2 and 3 at their known locations")
	return ""
}

// day6WallLength returns the number of steps along one wall: the distance from
// corner A to its closest other corner.
func day6WallLength(distsA map[string]int, corners []string) int {
	wallLength := -1
	for _, corner := range corners {
		d := distsA[corner]
		if d > 0 && (wallLength == -1 || d < wallLength) {
			wallLength = d
		}
	}
	return wallLength
}

// day6LandsOn reports whether light, shifted by (shiftX, shiftY), lands on its known location.
func day6LandsOn(coords map[string][]int, knownLocations map[string][]int, light string, shiftX, shiftY int) bool {
	return coords[light][0]+shiftX == knownLocations[light][0] &&
		coords[light][1]+shiftY == knownLocations[light][1]
}

// day6BuildCoords gives every light a [row, col] in the grid.
// Corner A goes at (0, 0) and adjCorner, a corner on the same wall as A, goes
// at (0, wallLength). Every other light is placed from its distance to those
// two corners. distsA holds the distances from corner A.
func day6BuildCoords(g Graph, distsA map[string]int, adjCorner string, wallLength int) map[string][]int {
	// Find dists from adjCorner (corner B)
	distsB := day6bfs(g, adjCorner)

	// For a light at (row, col):
	//   distA = row + col
	//   distB = row + (wallLength - col)
	// so col = (distA - distB + wallLength) / 2 and row = distA - col
	coords := map[string][]int{}
	for light := range g {
		distA, distB := distsA[light], distsB[light]
		col := (distA - distB + wallLength) / 2
		row := distA - col
		coords[light] = []int{row, col}
	}

	return coords
}
