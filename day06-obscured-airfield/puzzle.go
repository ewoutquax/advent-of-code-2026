package day06obscuredairfield

import (
	"container/heap"
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Wire struct {
		Layer              int
		Name               string
		Wires              []*Wire
		DistanceFromTarget int
		virtualLocation    image.Point
	}
	Grid map[string]*Wire
)

type Path struct {
	PrevPath *Path
	Wire     *Wire
	Distance int
}

type PathHeap []*Path

func (h PathHeap) Len() int           { return len(h) }
func (h PathHeap) Less(i, j int) bool { return h[i].Distance < h[j].Distance }
func (h PathHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *PathHeap) Push(x any)        { *h = append(*h, x.(*Path)) }

func (h *PathHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

const Day string = "06"

func (g Grid) MiddlePoint() string {
	var middleWire string = ""
	maxLayer := 0

	for _, wire := range g {
		if maxLayer < wire.Layer {
			maxLayer = wire.Layer
			middleWire = wire.Name
		}
	}

	fmt.Printf("maxLayer: %v\n", maxLayer)
	return middleWire
}

func (g Grid) SetLayerNrForCornersAndEdges() {
	nrCorners := 0
	nrEdges := 0
	for _, wire := range g {
		if len(wire.Wires) <= 3 {
			wire.Layer = 0
		}
		if len(wire.Wires) == 2 {
			nrCorners++
		}
		if len(wire.Wires) == 3 {
			nrEdges++
		}
	}

	fmt.Printf("nrCorners: %v\n", nrCorners)
	fmt.Printf("nrEdges: %v\n", nrEdges)
}

func (w *Wire) SetLayerNr(prevLayerNr int) {
	if w.Layer != math.MaxInt {
		// Layer is already known
		// fmt.Printf("Wire %s already has a layer: %d\n", w.Name, w.Layer)
		return
	}

	// Set layernr if current wire is neighbour to a wire with prevLayerNr
	minLayer := math.MaxInt
	for _, w1 := range w.Wires {
		minLayer = min(minLayer, w1.Layer)
	}
	if minLayer == prevLayerNr {
		w.Layer = prevLayerNr + 1
		fmt.Printf("set layer for wire %s: %d\n", w.Name, w.Layer)
	}
}

func (w *Wire) isCorner() bool { return len(w.Wires) == 2 }

func LocationOfTarget(
	targetName string,
	references map[string]image.Point,
	grid Grid,
) string {

	// Find the first corner
	var firstCorner, secondCorner *Wire = nil, nil
	for _, wire := range grid {
		if wire.isCorner() {
			secondCorner = wire
			secondCorner.virtualLocation = image.Pt(0, 0)
			break
		}
	}

	fmt.Printf("secondCorner: %v\n", secondCorner)

	pathHeap := PathHeap{
		&Path{
			Wire:     secondCorner,
			Distance: 0,
			PrevPath: nil,
		},
	}

	heap.Init(&pathHeap)
	visitedWires := make(map[string]struct{})
	visitedWires[secondCorner.Name] = struct{}{}
	var currentPath *Path
	for firstCorner == nil && len(pathHeap) > 0 {
		currentPath = heap.Pop(&pathHeap).(*Path)
		fmt.Printf("currentPath: %v\n", currentPath.Wire.Name)

		if currentPath.Wire != secondCorner && currentPath.Wire.isCorner() {
			firstCorner = currentPath.Wire
			fmt.Println("firstCorner is found")
		}

		for _, nextWire := range currentPath.Wire.Wires {
			if _, ok := visitedWires[nextWire.Name]; !ok {
				visitedWires[nextWire.Name] = struct{}{}
				fmt.Printf("Pushing nextWire: %v\n", nextWire.Name)
				heap.Push(&pathHeap, &Path{
					PrevPath: currentPath,
					Wire:     grid[nextWire.Name],
					Distance: currentPath.Distance + 1,
				})
			}
		}
	}

	x := 0
	for currentPath != nil {
		grid[currentPath.Wire.Name].virtualLocation = image.Pt(x, 0)
		fmt.Printf("Set coordinate for wire %v: %s\n", currentPath.Wire.Name, currentPath.Wire.virtualLocation.String())
		currentPath = currentPath.PrevPath
		x++
	}

	maxValue := x - 1

	for y := 0; y <= maxValue-1; y++ {
		for x := 0; x <= maxValue; x++ {
			for _, wire := range grid {
				if wire.virtualLocation.X == x && wire.virtualLocation.Y == y {
					// Set the neighbours without location (should be one), to the location below the current
					for _, w1 := range wire.Wires {
						if w1.virtualLocation.X == -1 {
							w1.virtualLocation = image.Pt(x, y+1)
							fmt.Printf("Location of %s: %s\n", w1.Name, w1.virtualLocation.String())
						}
					}
				}
			}
		}
	}

	for name, absoluteLoc := range references {
		fmt.Printf("%s; virtualLocation %s; absoluteLoc: %s\n", name, grid[name].virtualLocation.String(), absoluteLoc.String())
	}
	fmt.Printf("%s; virtualLocation %s; absoluteLoc: %s\n", targetName, grid[targetName].virtualLocation.String(), "?")

	panic("Unexpected")
}

func isValid(currentLoc image.Point, references map[string]image.Point, referenceDistances map[string]int) bool {
	for name, referenceLoc := range references {
		distance := manhattanDistance(currentLoc, referenceLoc)
		if distance != referenceDistances[name] {
			return false
		}
	}

	return true
}

func manhattanDistance(currentLoc, referenceLoc image.Point) int {
	return abs(currentLoc.X-referenceLoc.X) + abs(currentLoc.Y-referenceLoc.Y)
}

func abs(i int) int {
	if i >= 0 {
		return i
	}
	return 0 - i
}

func ParseInput(lines []string) Grid {
	var grid Grid = make(Grid)

	for _, line := range lines {
		from, tos := parseLine(line)
		grid[from] = &Wire{
			Layer:              math.MaxInt,
			Name:               from,
			Wires:              make([]*Wire, 0, 4),
			DistanceFromTarget: math.MaxInt,
			virtualLocation:    image.Pt(-1, -1),
		}
		for _, to := range tos {
			grid[to] = &Wire{
				Layer:              math.MaxInt,
				Name:               to,
				Wires:              make([]*Wire, 0, 4),
				DistanceFromTarget: math.MaxInt,
				virtualLocation:    image.Pt(-1, -1),
			}
		}
	}

	for _, line := range lines {
		fromName, toNames := parseLine(line)
		from := grid[fromName]

		for _, toName := range toNames {
			to := grid[toName]

			from.Wires = append(from.Wires, to)
			to.Wires = append(to.Wires, from)
		}
	}

	grid.SetLayerNrForCornersAndEdges()
	gridDimensions := math.Sqrt(float64((len(grid))))
	maxLayers := int(math.Ceil(gridDimensions / 2))
	fmt.Printf("maxLayers: %v\n", maxLayers)
	for currentLayerNr := range maxLayers - 1 {
		for _, wire := range grid {
			wire.SetLayerNr(currentLayerNr)
		}
	}

	return grid
}

func parseLine(line string) (string, []string) {
	parts := strings.Split(line, "-")
	tos := strings.Split(parts[1], ",")

	return parts[0], tos
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)

	references := map[string]image.Point{
		"1": image.Pt(47, 30),
		"2": image.Pt(29, 59),
		"3": image.Pt(56, 35),
	}

	grid := ParseInput(lines)
	fmt.Printf("grid.MiddlePoint(): %v\n", grid.MiddlePoint())
	fmt.Printf("LocationOfTarget(\"2026\", references, grid): %v\n", LocationOfTarget("2026", references, grid))
}

func init() {
	runner.Register(Day, solve)
}
