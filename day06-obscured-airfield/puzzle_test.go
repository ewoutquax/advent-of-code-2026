package day06obscuredairfield_test

import (
	"fmt"
	"image"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day06-obscured-airfield"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	grid := ParseInput(testInput())

	fmt.Printf("grid: %v\n", grid)

	assert.IsType(t, Grid{}, grid)
	assert.Len(t, grid, 9)

	assert.Len(t, grid["5"].Wires, 3)
	assert.Equal(t, 0, grid["5"].Layer)

	assert.Len(t, grid["6"].Wires, 4)
	assert.Equal(t, 1, grid["6"].Layer)
}

func TestGridMiddlePoint(t *testing.T) {
	grid := ParseInput(testInput())

	middleWire := grid.MiddlePoint()
	assert.Equal(t, "6", middleWire)
}

func TestLocationOfTarget(t *testing.T) {
	grid := ParseInput(testInput())

	targets := map[string]image.Point{
		"1": image.Pt(11, 20),
		"2": image.Pt(10, 22),
		"3": image.Pt(12, 20),
	}

	location := LocationOfTarget("7", targets, grid)
	fmt.Printf("location: %v\n", location)
}

func testInput() []string {
	return []string{
		"7-8",
		"6-9,8",
		"1-4,6",
		"5-7,6,2",
		"9-2,4",
		"3-1",
		"8-3",
	}
}
