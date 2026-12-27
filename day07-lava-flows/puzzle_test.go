package day07lavaflows_test

import (
	"fmt"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day07-lava-flows"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	rows := ParseInput(testInputShovel())

	assert := assert.New(t)
	assert.IsType([]Row{}, rows)
	assert.Len(rows, 8)

	firstRow := rows[0]
	assert.Len(firstRow, 3)
	assert.Equal(float64(1), firstRow["A"])
	assert.Equal(float64(10606), firstRow["x"])
	assert.Equal(float64(13707), firstRow["y"])

	secondRow := rows[1]
	assert.Len(secondRow, 4)
	assert.Equal(float64(-1), secondRow["A"])
	assert.Equal(float64(1), secondRow["B"])
	assert.Equal(float64(17), secondRow["x"])
	assert.Equal(float64(-161), secondRow["y"])

	lastRow := rows[len(rows)-1]
	fmt.Printf("lastRow: %v\n", lastRow)
	assert.Len(lastRow, 5)
	assert.Equal(float64(1), lastRow["D"])
	assert.Equal(float64(-0.5), lastRow["E"])
	assert.Equal(float64(-0.5), lastRow["B"])
	assert.Equal(float64(0), lastRow["x"])
	assert.Equal(float64(0), lastRow["y"])
}

func TestRowFindPivots(t *testing.T) {
	assert := assert.New(t)

	rows := ParseInput(testInputShovel())

	pivotsFirstRow := rows[0].FindPivots()
	assert.Len(pivotsFirstRow, 1)
	assert.Equal("A", pivotsFirstRow[0])

	pivotsSecondRow := rows[1].FindPivots()
	assert.Len(pivotsSecondRow, 1)

	pivotsLastRow := rows[len(rows)-1].FindPivots()
	assert.Len(pivotsLastRow, 1)
}

func TestEliminateSuperSimple(t *testing.T) {
	input := []string{
		"A is at 1,2",
		"B is +3,+4 from A",
	}

	rows := ParseInput(input)
	EliminateVars(rows)

	updatedFirstRow := rows[0]
	assert.Equal(t, float64(1), updatedFirstRow["x"])
	assert.Equal(t, float64(2), updatedFirstRow["y"])
	assert.Equal(t, float64(1), updatedFirstRow["A"])

	updatedSecondRow := rows[1]
	assert.Equal(t, float64(4), updatedSecondRow["x"])
	assert.Equal(t, float64(6), updatedSecondRow["y"])
	assert.Equal(t, float64(0), updatedSecondRow["A"])
	assert.Equal(t, float64(1), updatedSecondRow["B"])
}

func TestFindShovel(t *testing.T) {
	rows := ParseInput(testInputShovel())
	EliminateVars(rows)

	loc := FindLocFor("SHOVEL", rows)
	assert.Equal(t, "10185,13797", loc)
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
