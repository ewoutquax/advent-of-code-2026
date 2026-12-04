package day03foggyforest

import (
	"fmt"
	"image"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Forest struct {
		Grid  [][]byte
		Trees []image.Point
	}
)

const Day string = "03"

func (f Forest) CountSquaresTilted() int {
	var count = 0

	for idx, topLeft := range f.Trees {
		for _, topRight := range f.Trees[idx:] {
			if topLeft.X < topRight.X && topLeft.Y <= topRight.Y {
				// We found the topRight tree; calculate the vectors
				dX := topRight.X - topLeft.X
				dY := topRight.Y - topLeft.Y

				if f.cornersContainsTrees(topLeft.X, topLeft.Y, dX, dY) {
					count++
				}
			}
		}
	}

	return count
}

func (f Forest) CountSquares() int {
	var count = 0

	for idx, pointTopLeft := range f.Trees {
		for _, pointTopRight := range f.Trees[idx+1:] {
			if pointTopLeft.X < pointTopRight.X && pointTopLeft.Y == pointTopRight.Y {
				size := pointTopRight.X - pointTopLeft.X

				if f.cornersContainsTrees(pointTopLeft.X, pointTopLeft.Y, size, 0) {
					count++
				}
			}
		}
	}

	return count
}

func (f Forest) cornersContainsTrees(x, y, dx, dy int) bool {
	corners := []image.Point{
		// image.Pt(x, y),
		// image.Pt(x+vx, y+vy),
		image.Pt(x-dy, y+dx),
		image.Pt(x+dx-dy, y+dx+dy),
	}

	for _, corner := range corners {
		if corner.Y < 0 || corner.Y >= len(f.Grid) {
			return false
		}
		if corner.X < 0 || corner.X >= len(f.Grid[y]) {
			return false
		}
		if f.Grid[corner.Y][corner.X] != '#' {
			return false
		}
	}

	return true
}

func CountSquares(f Forest) int       { return f.CountSquares() }
func CountSquaresTilted(f Forest) int { return f.CountSquaresTilted() }

func ParseInput(lines [][]byte) Forest {
	var forest = Forest{
		Grid:  lines,
		Trees: make([]image.Point, 0),
	}

	for y, line := range lines {
		for x := range len(line) {
			if line[x] == '#' {
				forest.Trees = append(forest.Trees, image.Pt(x, y))
			}
		}
	}

	return forest
}

func solve(filePath string) {
	lines := utils.ReadFileAsBytes(filePath)
	forest := ParseInput(lines)

	fmt.Printf("CountSquares(forest): %v\n", CountSquares(forest))
	fmt.Printf("CountSquaresTilted(forest): %v\n", CountSquaresTilted(forest))
}

func init() {
	runner.Register(Day, solve)
}
