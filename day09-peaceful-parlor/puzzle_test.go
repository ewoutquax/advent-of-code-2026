package day09peacefulparlor_test

import (
	"fmt"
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
	assert.Equal(3, mainboard.NrGroups)
	assert.Equal(Group(4), mainboard.MaxGroupNr)

	// Assert the group of each tile
	tile1 := mainboard.Tiles[image.Pt(0, 2)]
	tile2 := mainboard.Tiles[image.Pt(0, 3)]
	tile3 := mainboard.Tiles[image.Pt(4, 2)]
	tile4 := mainboard.Tiles[image.Pt(3, 3)]

	assert.Equal(Group(1), tile1.Group)
	assert.Equal(Group(1), tile2.Group)
	assert.Equal(Group(2), tile3.Group)
	assert.Equal(Group(4), tile4.Group)

	// Assert optional ports of the tiles on the sides
	tileTop := mainboard.Tiles[image.Pt(2, 0)]    // This is also blocked by the '#' to the left
	tileRight := mainboard.Tiles[image.Pt(5, 2)]  // This is NOT blocked by the 'F' to the left
	tileBottom := mainboard.Tiles[image.Pt(4, 5)] // This is also blocked by the '#' to the right
	tileLeft := mainboard.Tiles[image.Pt(0, 4)]   // This is also blocked by the 'L' above

	tileBottomLeft := mainboard.Tiles[image.Pt(0, 5)]  // This is a corner
	tileBottomRight := mainboard.Tiles[image.Pt(5, 5)] // This is a corner

	assert.Equal(12, tileTop.OptionalPortsValue)
	assert.Equal(13, tileRight.OptionalPortsValue)
	assert.Equal(3, tileBottom.OptionalPortsValue)
	assert.Equal(6, tileLeft.OptionalPortsValue)

	assert.Equal(3, tileBottomLeft.OptionalPortsValue)
	assert.Equal(9, tileBottomRight.OptionalPortsValue)
}

func TestTilePossibleShapes(t *testing.T) {
	var err error
	tileAll := Tile{
		Char:               ".",
		RequiredPortsValue: 0,
		OptionalPortsValue: 15,
	}

	err = tileAll.FindPossibleChars()
	assert.Nil(t, err)
	assert.Len(t, tileAll.PossibleChars, 6)
	assert.Equal(t, []string{"-", "7", "F", "J", "L", "|"}, tileAll.PossibleChars)

	// Tile with required corner
	tileCorner := Tile{
		Char:               ".",
		RequiredPortsValue: 3,
		OptionalPortsValue: 15,
	}
	err = tileCorner.FindPossibleChars()
	assert.Nil(t, err)
	assert.Equal(t, []string{"L"}, tileCorner.PossibleChars)

	// Tile with required straight
	tileStraight := Tile{
		Char:               ".",
		RequiredPortsValue: 10,
		OptionalPortsValue: 15,
	}
	err = tileStraight.FindPossibleChars()
	assert.Nil(t, err)
	assert.Equal(t, []string{"-"}, tileStraight.PossibleChars)

	// Tile with 3 required ports
	tileTooManyRequired := Tile{
		Char:               ".",
		RequiredPortsValue: 7,
		OptionalPortsValue: 15,
	}
	err = tileTooManyRequired.FindPossibleChars()
	assert.NotNil(t, err)

	// Tile with no optional port above
	tileDirUpBlocked := Tile{
		Char:               ".",
		RequiredPortsValue: 0,
		OptionalPortsValue: 14,
	}
	err = tileDirUpBlocked.FindPossibleChars()
	assert.Nil(t, err)
	assert.Equal(t, []string{"-", "7", "F"}, tileDirUpBlocked.PossibleChars)
}

func TestGridDeductTileChar(t *testing.T) {
	assert := assert.New(t)
	mainboard := ParseInput(testInput())

	tile := mainboard.Tiles[image.Pt(0, 0)]

	assert.True(tile.IsKnown())
	tile.DeductValue(&mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("F", tile.Char)

	tile = mainboard.Tiles[image.Pt(0, 1)]
	assert.False(tile.IsKnown())
	tile.DeductValue(&mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("L", tile.Char)

	tile = mainboard.Tiles[image.Pt(3, 2)]
	assert.False(tile.IsKnown())
	tile.DeductValue(&mainboard)
	assert.True(tile.IsKnown())
	assert.Equal("J", tile.Char)

	tile = mainboard.Tiles[image.Pt(3, 4)]
	assert.False(tile.IsKnown())
	tile.DeductValue(&mainboard)
	assert.False(tile.IsKnown())
}

func TestMainboardPrintTime(t *testing.T) {
	mainboardSmall := ParseInput(testInputSmall())

	printTimeMs := mainboardSmall.PrintTimeMs()
	assert.Equal(t, 50104, printTimeMs)
}

func TestDeduceValueAllTiles(t *testing.T) {
	mainboardMedium := ParseInput(testInput())
	DeduceValuesAllTiles(&mainboardMedium)
	printTimeMedium := mainboardMedium.PrintTimeMs()

	mainboardLarge := ParseInput(testInputLarge())
	DeduceValuesAllTiles(&mainboardLarge)
	printTimeLarge := mainboardLarge.PrintTimeMs()

	assert.Equal(t, 290521, printTimeMedium)
	assert.Equal(t, 1853455, printTimeLarge)
}

func TestMainboardDetectIllegalMove(t *testing.T) {
	mainboard := ParseInput(testInputMultiple())

	tile1 := mainboard.Tiles[image.Pt(2, 0)]
	tile2 := mainboard.Tiles[image.Pt(2, 1)]

	err1 := mainboard.SetTileChar(tile1.Location, "F")
	err2 := mainboard.SetTileChar(tile2.Location, "L")

	assert.Nil(t, err1)
	assert.NotNil(t, err2)
}

func TestFillComplete(t *testing.T) {
	mainboard := ParseInput(testInputMultiple())

	completeMainboard, err := FillComplete(mainboard)

	assert.Nil(t, err)
	assert.IsType(t, Mainboard{}, completeMainboard)

	mainboardLarge := ParseInput(testInputLarge())
	completeMainboardLarge, err := FillComplete(mainboardLarge)
	printTime := completeMainboardLarge.PrintTimeMs()

	for y := range completeMainboardLarge.MaxY + 1 {
		for x := range completeMainboardLarge.MaxX + 1 {
			fmt.Printf("%s", completeMainboardLarge.Tiles[image.Pt(x, y)].Char)
		}
		fmt.Println()
	}

	assert.Nil(t, err)
	assert.Equal(t, 2663193, printTime)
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

func testInputLarge() []string {
	return []string{
		"..........",
		".|.F..|...",
		"..|....-..",
		"...L.F-..J",
		"L...#...-.",
		".....-...|",
		"..7#L..|..",
		"|.........",
		"..||..-.-.",
		"..........",
	}
}

func testInputMultiple() []string {
	return []string{
		"F..7",
		"L..J",
	}
}
