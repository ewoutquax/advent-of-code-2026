package day10icyexpanse

import (
	"container/heap"
	"fmt"
	"image"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Direction uint
	Path      struct {
		Robots            []image.Point
		EstimatedDistance int
		NrSteps           int
	}
	PathHeap []Path
	Maze     struct {
		lines []string

		Shelters []image.Point
		Robots   []image.Point
	}
)

const (
	DirectionUp Direction = iota + 1
	DirectionRight
	DirectionDown
	DirectionLeft
)

func (h PathHeap) Len() int { return len(h) }
func (h PathHeap) Less(i, j int) bool {
	return h[i].NrSteps+h[i].EstimatedDistance < h[j].NrSteps+h[j].EstimatedDistance
}
func (h PathHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *PathHeap) Push(x any)   { *h = append(*h, x.(Path)) }

func (h *PathHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

const Day string = "10"

var (
	vectors = []image.Point{
		image.Pt(0, -1),
		image.Pt(1, 0),
		image.Pt(0, 1),
		image.Pt(-1, 0),
	}

	allDirections = []Direction{
		DirectionUp,
		DirectionRight,
		DirectionDown,
		DirectionLeft,
	}
)

func TotalStepsForRegionBroadcastMode(maze Maze) int {
	distancesToShelters := distancesToShelters(maze)

	visitedStats := make(map[string]int)

	pathHeap := PathHeap{
		Path{
			Robots:  maze.Robots,
			NrSteps: 0,
		},
	}
	heap.Init(&pathHeap)

	hashShelters := RobotsToHash(maze.Shelters)

	for pathHeap.Len() > 0 {
		currentPath := heap.Pop(&pathHeap).(Path)
		hash := RobotsToHash(currentPath.Robots)

		if hash == hashShelters {
			return currentPath.NrSteps
		}

		if prevNrSteps, ok := visitedStats[hash]; !ok || ok && currentPath.NrSteps < prevNrSteps {
			visitedStats[hash] = currentPath.NrSteps

			for _, direction := range allDirections {
				newRobots := applyDirection(currentPath.Robots, direction, maze)
				maxDistance := maxDistanceToShelter(newRobots, distancesToShelters)

				heap.Push(&pathHeap, Path{
					Robots:            newRobots,
					EstimatedDistance: maxDistance,
					NrSteps:           currentPath.NrSteps + 1,
				})
			}
		}
	}

	panic("Unexpected")
}

func maxDistanceToShelter(robots []image.Point, distanceToShelter map[image.Point]int) int {
	var maxDistance int = 0

	for _, robot := range robots {
		maxDistance = max(maxDistance, distanceToShelter[robot])
	}

	return maxDistance
}

func distancesToShelters(maze Maze) map[image.Point]int {
	var distanceToShelter map[image.Point]int = make(map[image.Point]int)

	for _, shelter := range maze.Shelters {
		pathHeap := PathHeap{
			Path{
				Robots:  []image.Point{shelter},
				NrSteps: 0,
			},
		}

		heap.Init(&pathHeap)
		for pathHeap.Len() > 0 {
			currentPath := heap.Pop(&pathHeap).(Path)
			if prevState, ok := distanceToShelter[currentPath.Robots[0]]; !ok || ok && currentPath.NrSteps < prevState {
				distanceToShelter[currentPath.Robots[0]] = currentPath.NrSteps

				for _, vector := range vectors {
					newLoc := currentPath.Robots[0].Add(vector)
					charNewLoc := maze.lines[newLoc.Y][newLoc.X]
					if charNewLoc == '.' || charNewLoc == '@' {
						newPath := Path{
							Robots:  []image.Point{newLoc},
							NrSteps: currentPath.NrSteps + 1,
						}
						heap.Push(&pathHeap, newPath)
					}
				}
			}
		}
	}

	return distanceToShelter
}

func TotalStepsForRegion(maze Maze) int {
	distance := distancesToShelters(maze)

	var nrSteps int = 0
	for _, robot := range maze.Robots {
		nrSteps += distance[robot]
	}

	return nrSteps
}

func ParseInput(regions [][]string) []Maze {
	var mazes []Maze = make([]Maze, len(regions))

	for idx, region := range regions {
		mazes[idx] = parseRegion(region)
	}

	return mazes
}

func SignalInterference(mazes []Maze) int {
	var product = 1

	for _, maze := range mazes {
		product *= TotalStepsForRegion(maze)
	}

	return product
}

func SignalInterferenceBroadcastMode(mazes []Maze) int {
	var product = 1

	for _, maze := range mazes {
		product *= TotalStepsForRegionBroadcastMode(maze)
	}

	return product
}

func parseRegion(lines []string) Maze {
	var maze Maze = Maze{
		lines:    lines,
		Shelters: make([]image.Point, 0),
		Robots:   make([]image.Point, 0),
	}

	for y, line := range lines {
		for x, char := range strings.Split(line, "") {
			if char == "@" {
				maze.Robots = append(maze.Robots, image.Pt(x, y))
			}
			if char == "S" {
				maze.Shelters = append(maze.Shelters, image.Pt(x, y))
			}
		}
	}

	return maze
}

func RobotsToHash(robots []image.Point) string {
	var hashes []string = make([]string, len(robots))

	for idx, robot := range robots {
		hashes[idx] = robot.String()
	}

	return strings.Join(hashes, ";")
}

func applyDirection(robots []image.Point, direction Direction, maze Maze) []image.Point {
	var newRobots []image.Point = make([]image.Point, len(robots))

	for idx, robot := range robots {
		newRobots[idx] = robot

		vector := map[Direction]image.Point{
			DirectionUp:    image.Pt(0, -1),
			DirectionRight: image.Pt(1, 0),
			DirectionDown:  image.Pt(0, 1),
			DirectionLeft:  image.Pt(-1, 0),
		}[direction]

		newLoc := robot.Add(vector)
		newChar := maze.lines[newLoc.Y][newLoc.X]
		if newChar == '.' || newChar == 'S' || newChar == '@' {
			newRobots[idx] = newLoc
		}
	}

	return newRobots
}

func directionToStep(d Direction) string {
	return map[Direction]string{
		DirectionUp:    "U",
		DirectionRight: "R",
		DirectionDown:  "D",
		DirectionLeft:  "L",
	}[d]
}

func solve(filePath string) {
	regions := utils.ReadFileAsBlocks(filePath)
	mazes := ParseInput(regions)

	fmt.Printf("SignalInterference(mazes): %v\n", SignalInterference(mazes))
	fmt.Printf("SignalInterferenceBroadcastMode(mazes): %v\n", SignalInterferenceBroadcastMode(mazes))
}

func init() {
	runner.Register(Day, solve)
}
