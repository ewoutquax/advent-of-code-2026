package day05rhytmicfactory_test

import (
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day05-rhytmic-factory"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	ParseInput(testInput())
}

func TestParseAppend(t *testing.T) {
	instructions := ParseInput("[9]")

	var number int = 0

	number = instructions[0](0)
	assert.Equal(t, 9, number)

	number = instructions[0](8)
	assert.Equal(t, 89, number)
}

func TestParseMultiply(t *testing.T) {
	instructions := ParseInput("[*11]")

	var number int = 0

	number = instructions[0](0)
	assert.Equal(t, 0, number)

	number = instructions[0](123)
	assert.Equal(t, 1353, number)
}

func TestParseDivide(t *testing.T) {
	instructions := ParseInput("[/7]")

	var number int = 0

	number = instructions[0](118)
	assert.Equal(t, 16, number)

	number = instructions[0](16)
	assert.Equal(t, 2, number)
}

func TestParseReplace(t *testing.T) {
	instructions := ParseInput("[1->8]")

	number := instructions[0](101)
	assert.Equal(t, 808, number)
}

func TestParseConvertToOctal(t *testing.T) {
	instructions := ParseInput("[oct]")

	var number int
	number = instructions[0](123)
	assert.Equal(t, 173, number)

	number = instructions[0](173)
	assert.Equal(t, 255, number)
}

func TestParseBackspace(t *testing.T) {
	instructions := ParseInput("[bksp]")

	var number int
	number = instructions[0](26)
	assert.Equal(t, 2, number)

	number = instructions[0](2)
	assert.Equal(t, 0, number)

	number = instructions[0](0)
	assert.Equal(t, 0, number)
}

func TestFindReachableNumbers(t *testing.T) {
	instructions := ParseInput(testInput())

	reachableNumbers := FindReachableNumbers(instructions)

	assert.Len(t, reachableNumbers, 22)
}

func TestSumReachableNumbers(t *testing.T) {
	instructions := ParseInput(testInput())

	sum := SumReachableNumbers(instructions)

	assert.Equal(t, 4268, sum)
}

func TestSumAllReachableNumbers(t *testing.T) {
	instructions := ParseInput(testInput())

	sum := SumAllReachableNumbers(instructions)

	assert.Equal(t, 35332647, sum)
}

func testInput() string {
	return "[9] [*9] [/2] [1->9] [oct] [bksp]"
}
