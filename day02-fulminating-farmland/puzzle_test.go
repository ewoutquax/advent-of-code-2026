package day02fulminatingfarmland_test

import (
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day02-fulminating-farmland"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	waypoints := ParseInput(testInput())

	assert := assert.New(t)
	assert.IsType([]Waypoint{}, waypoints)
	assert.Len(waypoints, 5)
	assert.Equal(WaypointOrange, waypoints[0])
	assert.Equal(WaypointBlue, waypoints[len(waypoints)-1])
}

func TestInitRobot(t *testing.T) {
	robot := InitRobot()

	assert := assert.New(t)
	assert.IsType(Robot{}, robot)
	assert.Equal(WaypointRed, robot.CurrentWaypoint)
	assert.Equal(0, robot.Distance)
}

func TestCalculateDistance(t *testing.T) {
	testCases := map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}

	for input, expectedDistance := range testCases {
		waypoints := ParseInput(input)

		actualDistance := CalculateDistance(waypoints)
		assert.Equal(t, expectedDistance, actualDistance)
	}
}

func TestMaxDistance(t *testing.T) {
	testCases := map[string]int{
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}

	for input, expectedMaxDistance := range testCases {
		waypoints := ParseInput(input)
		actualMaxDistance := MaxDistance(waypoints)

		assert.Equal(t, expectedMaxDistance, actualMaxDistance)

	}
}

func testInput() string {
	return "obbvb"
}
