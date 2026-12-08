package day07lavaflows_test

import (
	"fmt"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day07-lava-flows"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	locations := ParseInput(testInputShovel())

	assert := assert.New(t)
	assert.IsType(map[string]*Location{}, locations)
	assert.Len(locations, 9)
	assert.Len(locations["SHOVEL"].Lines, 1)
	assert.Len(locations["A"].Lines, 2)
	assert.Len(locations["B"].Lines, 2)
	assert.Len(locations["H"].Lines, 1)
}

func TestLocationGetCoordinateAbsolute(t *testing.T) {
	locations := ParseInput(testInputShovel())
	assert.Equal(t, "(10606,13707)", GetCoordinate("A", locations).String())
}

func TestLocationGetCoordinateFrom(t *testing.T) {
	locations := ParseInput(testInputShovel())
	assert.Equal(t, "(10623,13546)", GetCoordinate("B", locations).String())
}

func TestLocationGetCoordinateBetween(t *testing.T) {
	locations := ParseInput(testInputShovel())
	assert.Equal(t, "(10185,13797)", GetCoordinate("SHOVEL", locations).String())
}

func TestLocationGetCoordinateExtendedAt(t *testing.T) {
	locations := ParseInput(testInputX())
	assert.Equal(t, "(10606,13707)", GetCoordinate("A", locations).String())
}

func TestLocationGetCoordinateExtendedFrom(t *testing.T) {
	locations := ParseInput(testInputX())
	assert.Equal(t, "(10589,13868)", GetCoordinate("B", locations).String())
}

func TestLocationGetCoordinateExtendedBetween(t *testing.T) {
	locations := ParseInput(testInputX())
	assert.Equal(t, "(11252,13597)", GetCoordinate("C", locations).String())
	assert.Equal(t, "(11252,13597)", GetCoordinate("X", locations).String())
}

func TestFindAllLocation(t *testing.T) {
	locations := ParseInput(testInputX())
	FindAllLocation(testInputX(), locations)

	assert.True(t, locations["X"].IsKnown)

	fmt.Printf("locations[\"X\"].Coordinate: %v\n", locations["X"].Coordinate)
}

func testInputShovel() []string {
	return []string{
		"A is at 10606,13707",
		"B is +17,-161 from A",
		"C is -91,+60 from D",
		"E is at 10379,13888",
		"G is +0,-0 from H",
		"SHOVEL is between F and C",
		"F is at 9960,13817",
		"D is between E and B",
	}
}

func testInputX() []string {
	return []string{
		"A is at 10606,13707",
		"A is +17,-161 from B",
		"F is at 9960,13817",
		"A is between F and C",
		"A is between X and F",
	}
}
