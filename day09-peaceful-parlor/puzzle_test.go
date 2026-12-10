package day09peacefulparlor_test

import (
	"image"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day09-peaceful-parlor"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	mainboard := ParseInput(testInput())

	assert := assert.New(t)
	assert.IsType(Mainboard{}, mainboard)
	assert.Len(mainboard.Tiles, 36)
	assert.Equal(5, mainboard.MaxX)
	assert.Equal(5, mainboard.MaxY)

	// assert edges have closed connections to grid-offsites
	assert.False(mainboard.Tiles[image.Pt(2, 0)].Connections[DirectionUp].IsOpen)
	assert.False(mainboard.Tiles[image.Pt(2, 5)].Connections[DirectionDown].IsOpen)
	assert.False(mainboard.Tiles[image.Pt(0, 1)].Connections[DirectionLeft].IsOpen)
	assert.False(mainboard.Tiles[image.Pt(5, 1)].Connections[DirectionRight].IsOpen)

	// Assert connections
	assert.Nil(mainboard.Tiles[image.Pt(0, 0)].Connections[DirectionUp].Tile)
	assert.Nil(mainboard.Tiles[image.Pt(0, 0)].Connections[DirectionLeft].Tile)
	assert.Equal("(1,0)", mainboard.Tiles[image.Pt(0, 0)].Connections[DirectionRight].Tile.Location.String())
	assert.Equal("(0,1)", mainboard.Tiles[image.Pt(0, 0)].Connections[DirectionDown].Tile.Location.String())
}

func TestGridDeductTileChar(t *testing.T) {
	assert := assert.New(t)
	mainboard := ParseInput(testInput())

	tile := mainboard.Tiles[image.Pt(0, 0)]
	assert.False(tile.IsKnown())

	tile.DeductValue(mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("F", tile.Char)

	tile = mainboard.Tiles[image.Pt(0, 1)]
	assert.False(tile.IsKnown())
	tile.DeductValue(mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("L", tile.Char)

	tile = mainboard.Tiles[image.Pt(3, 2)]
	assert.False(tile.IsKnown())
	tile.DeductValue(mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("J", tile.Char)

	tile = mainboard.Tiles[image.Pt(3, 4)]
	assert.False(tile.IsKnown())
	tile.DeductValue(mainboard)
	assert.False(tile.IsKnown())
}

func TestMainboardPrintTime(t *testing.T) {
	mainboardSmall := ParseInput(testInputSmall())

	printTimeMs := mainboardSmall.PrintTimeMs()
	assert.Equal(t, 50104, printTimeMs)
}

func TestDeduceValueAllTiles(t *testing.T) {
	mainboard := ParseInput(testInput())

	DeduceValuesAllTiles(mainboard)
	printTime := mainboard.PrintTimeMs()

	assert.Equal(t, 290521, printTime)
}

func testInput() []string {
	return []string{
		"...#..",
		"......",
		"F...F.",
		"L..7..",
		"......",
		"...#..",
	}
}

func testInputSmall() []string {
	return []string{
		"F-7",
		"|#|",
		"L-J",
	}
}
