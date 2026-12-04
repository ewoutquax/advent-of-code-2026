package day04perilouspier_test

import (
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day04-perilous-pier"
	"github.com/stretchr/testify/assert"
)

func TestRepeaterLength(t *testing.T) {
	testCases := map[int]int{
		0: 3,
		1: 2,
		2: 5,
		3: 4,
		4: 1,
		5: 1,
	}

	codes := testInput()
	for idx, expectedRepeaterLenght := range testCases {
		barCode := ParseInput(codes[idx])

		actualRepeaterLength := RepeaterLength(barCode)
		assert.Equal(t, expectedRepeaterLenght, actualRepeaterLength, codes[idx])
	}
}

func testInput() []string {
	return []string{
		"rgbrgbrgbr",
		"?rv",
		"o??v???y",
		"??bg?v??",
		"??b?????",
		"???",
	}
}
