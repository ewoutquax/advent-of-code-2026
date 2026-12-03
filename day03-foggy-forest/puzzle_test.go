package day03foggyforest_test

import (
	"image"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day03-foggy-forest"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	forest := ParseInput(testInputAsBytes())

	assert := assert.New(t)
	assert.IsType(Forest{}, forest)

	assert.Len(forest.Trees, 7)
	assert.Equal(image.Pt(0, 0), forest.Trees[0])
	assert.Equal(image.Pt(2, 2), forest.Trees[2])
	assert.Equal(image.Pt(4, 4), forest.Trees[len(forest.Trees)-1])
}

func TestForestCountSquares(t *testing.T) {
	forest := ParseInput(testInputAsBytes())

	count := forest.CountSquares()
	assert.Equal(t, 2, count)
}

func TestForestCountSquaresTilted(t *testing.T) {
	forest := ParseInput(testInputTiltedAsBytes())

	count := forest.CountSquaresTilted()
	assert.Equal(t, 6, count)
}

func testInputAsBytes() [][]byte {
	return [][]byte{
		[]byte("#...#"),
		[]byte("....."),
		[]byte("..#.#"),
		[]byte("....."),
		[]byte("#.#.#"),
	}
}

func testInputTiltedAsBytes() [][]byte {
	return [][]byte{
		[]byte("#..#..#"),
		[]byte("......."),
		[]byte("......."),
		[]byte("#..#..#"),
		[]byte("......."),
		[]byte("......."),
		[]byte("#..#..#"),
	}
}
