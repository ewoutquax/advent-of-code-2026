package day03foggyforest_test

import (
	"image"
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day03-foggy-forest"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	forest := ParseInput(testInput())

	assert := assert.New(t)
	assert.IsType(Forest{}, forest)
	assert.Equal(4, forest.MaxX)
	assert.Equal(4, forest.MaxY)

	assert.Len(forest.Trees, 7)
	assert.Contains(forest.Trees, image.Pt(0, 0))
	assert.Contains(forest.Trees, image.Pt(2, 2))
}

func TestForestCountSquares(t *testing.T) {
	forest := ParseInput(testInput())

	count := forest.CountSquares()
	assert.Equal(t, 2, count)
}

func TestForestCountSquaresSkewed(t *testing.T) {
	forest := ParseInput(testInputSkewed())

	count := forest.CountSquaresSkewed()
	assert.Equal(t, 6, count)
}

func testInput() []string {
	return []string{
		"#...#",
		".....",
		"..#.#",
		".....",
		"#.#.#",
	}
}
func testInputSkewed() []string {
	return []string{
		"#..#..#",
		".......",
		".......",
		"#..#..#",
		".......",
		".......",
		"#..#..#",
	}
}
