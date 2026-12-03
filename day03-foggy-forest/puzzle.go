package day03foggyforest

import (
	"fmt"
	"image"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Tree   struct{}
	Forest struct {
		MaxX  int
		MaxY  int
		Trees map[image.Point]Tree
	}
)

const Day string = "03"

func (f Forest) CountSquaresSkewed() int {
	var count = 0

	for topLeftPoint := range f.Trees {
		// Find all trees to the right and below the current tree, to get the topRightPoint
		for topRightPoint := range f.Trees {
			if topLeftPoint.X < topRightPoint.X && topLeftPoint.Y <= topRightPoint.Y {
				// Calculate the vector
				vX := topRightPoint.X - topLeftPoint.X
				vY := topRightPoint.Y - topLeftPoint.Y

				// Are there trees on the other 2 corners?
				bottomLeftPoint := image.Pt(topLeftPoint.X-vY, topLeftPoint.Y+vX)
				bottomRightPoint := image.Pt(topLeftPoint.X+vX-vY, topLeftPoint.Y+vX+vY)

				if _, ok := f.Trees[bottomLeftPoint]; ok {
					if _, ok := f.Trees[bottomRightPoint]; ok {
						count++
					}
				}
			}
		}
	}

	return count
}

func (f Forest) CountSquares() int {
	var count = 0

	for y := range f.MaxY {
		for x := range f.MaxX {
			maxSize := min(f.MaxY-y, f.MaxX-x)
			for size := 1; size <= maxSize; size++ {
				if f.cornersContainsTrees(x, y, size, 0) {
					count++
				}
			}
		}
	}

	return count
}

func (f Forest) cornersContainsTrees(x, y, size, skew int) bool {
	corners := []image.Point{
		image.Pt(x, y),
		image.Pt(x-skew, y+size-skew),
		image.Pt(x+size-skew, y+skew),
		image.Pt(x+size-skew-skew, y+size),
	}

	for _, corner := range corners {
		if _, ok := f.Trees[corner]; !ok {
			return false
		}
	}

	return true
}

func CountSquares(f Forest) int       { return f.CountSquares() }
func CountSquaresSkewed(f Forest) int { return f.CountSquaresSkewed() }

func ParseInput(lines []string) Forest {
	var forest = Forest{
		Trees: make(map[image.Point]Tree),
		MaxX:  len(lines[0]) - 1,
		MaxY:  len(lines) - 1,
	}

	for y, line := range lines {
		for x, char := range strings.Split(line, "") {
			if char == "#" {
				forest.Trees[image.Pt(x, y)] = Tree{}
			}
		}
	}

	return forest
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	forest := ParseInput(lines)

	fmt.Printf("CountSquares(forest): %v\n", CountSquares(forest))
	fmt.Printf("CountSquaresSkewed(forest): %v\n", CountSquaresSkewed(forest))
}

func init() {
	runner.Register(Day, solve)
}
