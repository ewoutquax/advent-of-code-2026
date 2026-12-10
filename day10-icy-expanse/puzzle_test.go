package day10icyexpanse_test

import (
	"image"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day10-icy-expanse"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	mazes := ParseInput(testInput())

	assert := assert.New(t)
	assert.IsType([]Maze{}, mazes)
	assert.Len(mazes[0].Shelters, 3)
	assert.Len(mazes[0].Robots, 3)

	// First region
	assert.Equal("(1,1)", mazes[0].Robots[0].String())

	// Last region
	assert.Equal("(17,1)", mazes[2].Robots[len(mazes[2].Robots)-1].String())
	assert.Equal("(23,7)", mazes[2].Shelters[len(mazes[2].Shelters)-1].String())
}

func TestMoveRobotToShelter(t *testing.T) {
	mazes := ParseInput(testInput())

	nrSteps := MoveRobotToShelter(mazes[0].Robots[0], mazes[0])
	assert.Equal(t, 8, nrSteps)
}

func TestTotalStepsForRegion(t *testing.T) {
	mazes := ParseInput(testInput())

	testCases := map[int]int{
		0: 28,
		1: 36,
		2: 48,
	}

	for region, expectedNrSteps := range testCases {
		actualNrSteps := TotalStepsForRegion(mazes[region])
		assert.Equal(t, expectedNrSteps, actualNrSteps)
	}
}

func TestTotalStepsForRegionBroadcastMode(t *testing.T) {
	mazes := ParseInput(testInput())

	testCases := map[int]int{
		0: 21,
		1: 16,
		2: 34,
	}

	for region, expectedNrSteps := range testCases {
		actualNrSteps := TotalStepsForRegionBroadcastMode(mazes[region])
		assert.Equal(t, expectedNrSteps, actualNrSteps)
	}
}

func TestSignalInterference(t *testing.T) {
	mazes := ParseInput(testInput())

	signalInterference := SignalInterference(mazes)

	assert.Equal(t, 48384, signalInterference)
}

func TestRobotsToHash(t *testing.T) {
	robots := []image.Point{
		image.Pt(1, 1),
		image.Pt(3, 1),
		image.Pt(2, 4),
	}

	hash := RobotsToHash(robots)

	assert.Equal(t, "(1,1);(3,1);(2,4)", hash)
}

func testInput() [][]string {
	return [][]string{
		{
			"###################",
			"#@#...#@....#@....#",
			"#.#.#.#.###.#.#####",
			"#...#.#.#.#.#.#...#",
			"#.#####.#.#.#.#.#.#",
			"#....S#...#S#...#S#",
			"###################",
		}, {
			"#########################",
			"#@..#.#@....#@..#.#@....#",
			"#.###.#.#####.#.#.#####.#",
			"#.....#.#...#.#.#.#.#...#",
			"#####.#.#.###.###.#.#.###",
			"#....S#....S#....S#....S#",
			"#########################",
		}, {
			"#########################",
			"#@..#...#@....#.#@......#",
			"#.#.#.#.#.#####.#.#.#####",
			"#.#...#.#.#.....#.#.....#",
			"#.#######.#.###.#.#####.#",
			"#...#...#.#...#.#.#...#.#",
			"#.#.#.###.###.#.#.###.#.#",
			"#.#....S#.....#S#...#..S#",
			"#########################",
		},
	}
}
