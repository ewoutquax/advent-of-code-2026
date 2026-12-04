package day04perilouspier

import (
	"fmt"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type Color uint8

const (
	ColorAny Color = iota
	ColorRed
	ColorOrange
	ColorYellow
	ColorGreen
	ColorBlue
	ColorViolet
)

const Day string = "04"

var codeToColor = map[string]Color{
	"?": ColorAny,
	"r": ColorRed,
	"o": ColorOrange,
	"y": ColorYellow,
	"g": ColorGreen,
	"b": ColorBlue,
	"v": ColorViolet,
}

type Barcode []Color

func (b Barcode) canBeLength(size int) bool {
	var values []Color = make([]Color, size)

	for idx := range b {
		color := b[idx]

		idxValue := idx % size

		if color != ColorAny {
			if values[idxValue] == ColorAny {
				values[idxValue] = color
			} else if values[idxValue] != color {
				return false
			}
		}
	}

	return true
}

func ParseInput(line string) []Color {
	var colors []Color = make([]Color, len(line))

	for idx, s := range strings.Split(line, "") {
		colors[idx] = toColor(s)
	}

	return colors
}

func RepeaterLength(barCode Barcode) int {
	for size := 1; size < len(barCode); size++ {
		if barCode.canBeLength(size) {
			return size
		}
	}

	return len(barCode)
}

func RepeaterLengthsSum(lines []string) int {
	var sum int = 0

	for _, line := range lines {
		barCode := ParseInput(line)
		sum += RepeaterLength(barCode)
	}

	return sum
}

func toColor(s string) Color {
	return codeToColor[s]
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)

	line := strings.Join(lines, "")

	fmt.Printf("RepeaterLengthsSum(lines): %v\n", RepeaterLengthsSum(lines))
	fmt.Printf("RepeaterLength(line): %v\n", RepeaterLength(ParseInput(line)))
}

func init() {
	runner.Register(Day, solve)
}
